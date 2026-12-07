package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const evidenceEnd = "<!-- /mina-pr-review evidence -->"

var (
	evidenceOpen  = regexp.MustCompile(`<!-- mina-pr-review (\{"kind":"evidence"[^\n]*?\}) -->`)
	evidenceStray = regexp.MustCompile(`<!-- mina-pr-review \{"kind":"evidence"[^\n]*?\} -->|` + regexp.QuoteMeta(evidenceEnd))
	markdownImage = regexp.MustCompile(`!\[([^\]]*)\]\(([^)\s]+)\)`)
	htmlImage     = regexp.MustCompile(`<img[^>]*>`)
	htmlAttr      = regexp.MustCompile(`\s(alt|src)="([^"]*)"`)
)

type evidenceImage struct {
	Scenario string `json:"scenario"`
	URL      string `json:"url"`
}

type evidenceBlock struct {
	CaptureSHA string          `json:"capture_sha"`
	Images     []evidenceImage `json:"images"`
}

// parseEvidenceBlock reads the marked UI evidence block from a PR description.
func parseEvidenceBlock(body string) (evidenceBlock, bool) {
	spans := evidenceSpans(body)
	if len(spans) == 0 {
		return evidenceBlock{}, false
	}
	block := body[spans[0][0]:spans[0][1]]
	var m marker
	if err := json.Unmarshal([]byte(evidenceOpen.FindStringSubmatch(block)[1]), &m); err != nil {
		return evidenceBlock{}, false
	}
	result := evidenceBlock{CaptureSHA: m.CaptureSHA, Images: []evidenceImage{}}
	for _, match := range markdownImage.FindAllStringSubmatch(block, -1) {
		result.Images = append(result.Images, evidenceImage{Scenario: match[1], URL: match[2]})
	}
	for _, tag := range htmlImage.FindAllString(block, -1) {
		image := evidenceImage{}
		for _, attr := range htmlAttr.FindAllStringSubmatch(tag, -1) {
			if attr[1] == "alt" {
				image.Scenario = attr[2]
			} else {
				image.URL = attr[2]
			}
		}
		if image.URL != "" {
			result.Images = append(result.Images, image)
		}
	}
	return result, true
}

type shot struct {
	path     string
	scenario string
}

type shotList []shot

func (s *shotList) String() string { return fmt.Sprint(len(*s)) }

func (s *shotList) Set(value string) error {
	path, scenario, ok := strings.Cut(value, "=")
	scenario = strings.Join(strings.Fields(scenario), " ")
	if !ok || path == "" || scenario == "" {
		return errors.New("--shot must be <image path>=<one-line demo scenario>")
	}
	if strings.ContainsAny(scenario, "<>*[]") {
		return errors.New("--shot scenarios cannot contain <, >, *, [ or ]")
	}
	*s = append(*s, shot{path: path, scenario: scenario})
	return nil
}

var imageExtensions = map[string]bool{".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".webp": true}

const (
	maxImageBytes  = 10 << 20
	maxAttachments = 50
)

func runEvidence(ctx context.Context, args []string, stdout io.Writer) error {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" || args[0] == "help" {
		return errors.New("usage: just pr-review evidence attach|verify [flags]")
	}
	switch args[0] {
	case "attach":
		return runEvidenceAttach(ctx, args[1:], stdout)
	case "verify":
		var t target
		flags := newFlags("evidence verify", &t)
		if err := parseFlags(flags, args[1:]); err != nil {
			return err
		}
		g := github{}
		if err := t.resolve(ctx, g, true); err != nil {
			return err
		}
		pr, err := fetchBody(ctx, g, t)
		if err != nil {
			return err
		}
		report := verifyEvidence(ctx, pr)
		if err := writeJSON(stdout, report); err != nil {
			return err
		}
		if !report.OK {
			return errors.New("evidence verification failed")
		}
		return nil
	default:
		return fmt.Errorf("unknown evidence command %q; use attach or verify", args[0])
	}
}

// fetchBody reads only the fields evidence commands need.
func fetchBody(ctx context.Context, g github, t target) (*pullRequest, error) {
	var view struct {
		Body       string `json:"body"`
		HeadRefOid string `json:"headRefOid"`
	}
	if err := g.cliJSON(ctx, &view, "pr", "view", fmt.Sprint(t.pr), "--repo", t.repo, "--json", "body,headRefOid"); err != nil {
		return nil, err
	}
	return &pullRequest{Repo: t, Number: t.pr, Body: view.Body, HeadRefOid: view.HeadRefOid}, nil
}

// runEvidenceAttach uploads screenshots as native attachments and rewrites the
// single marked evidence block in the PR description.
func runEvidenceAttach(ctx context.Context, args []string, stdout io.Writer) error {
	var t target
	var shots shotList
	flags := newFlags("evidence attach", &t)
	captureSHA := flags.String("sha", "", "commit the screenshots were captured at (default: local HEAD)")
	flags.Var(&shots, "shot", "<image path>=<one-line demo scenario>; repeat per screenshot")
	if err := parseFlags(flags, args); err != nil {
		return err
	}
	if len(shots) == 0 || len(shots) > maxAttachments {
		return fmt.Errorf("pass 1 to %d --shot flags (gh attaches at most %d files per edit)", maxAttachments, maxAttachments)
	}
	if *captureSHA == "" {
		head, err := gitOutput(ctx, "rev-parse", "HEAD")
		if err != nil {
			return fmt.Errorf("resolve local HEAD (pass --sha): %w", err)
		}
		*captureSHA = head
	}
	if !shaPattern.MatchString(*captureSHA) {
		return errors.New("--sha must be a full commit SHA")
	}
	scenarios := make([]string, 0, len(shots))
	for _, s := range shots {
		scenarios = append(scenarios, s.scenario)
	}
	if err := privacyLint("evidence scenarios", strings.Join(scenarios, "\n")); err != nil {
		return err
	}

	dir, err := os.MkdirTemp("", "prreview-evidence-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	var block strings.Builder
	fmt.Fprintf(&block, "%s\n### UI evidence\n\nCaptured at `%s` with demo data.\n", marker{Kind: kindEvidence, CaptureSHA: *captureSHA}.encode(), short(*captureSHA))
	attachArgs := []string{}
	for i, s := range shots {
		ext := strings.ToLower(filepath.Ext(s.path))
		if !imageExtensions[ext] {
			return fmt.Errorf("%s: only png, jpg, gif and webp screenshots are supported", s.path)
		}
		data, err := os.ReadFile(s.path)
		if err != nil {
			return err
		}
		if len(data) > maxImageBytes {
			return fmt.Errorf("%s: larger than GitHub's 10 MB image limit", s.path)
		}
		name := fmt.Sprintf("evidence-%d%s", i+1, ext)
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil {
			return err
		}
		fmt.Fprintf(&block, "\n**%s**\n\n![%s](./%s)\n", s.scenario, s.scenario, name)
		attachArgs = append(attachArgs, "--attach", filepath.Join(dir, name))
	}
	block.WriteString("\n" + evidenceEnd)

	g := github{}
	if err := t.resolve(ctx, g, true); err != nil {
		return err
	}
	unlock, err := lockPR(ctx, t)
	if err != nil {
		return err
	}
	defer unlock()
	pr, err := fetchBody(ctx, g, t)
	if err != nil {
		return err
	}
	if *captureSHA != pr.HeadRefOid {
		return fmt.Errorf("capture SHA %s is not the PR head %s; push first and capture at the head", short(*captureSHA), short(pr.HeadRefOid))
	}
	body := replaceEvidenceBlock(pr.Body, block.String())
	bodyFile := filepath.Join(dir, "body.md")
	if err := os.WriteFile(bodyFile, []byte(body), 0o600); err != nil {
		return err
	}
	editArgs := append([]string{"pr", "edit", fmt.Sprint(t.pr), "--repo", t.repo, "--body-file", bodyFile}, attachArgs...)
	if _, err := g.exec(ctx, nil, editArgs...); err != nil {
		// gh may have rewritten the description before failing; show its state.
		if after, fetchErr := fetchBody(ctx, g, t); fetchErr == nil {
			_ = writeJSON(stdout, verifyEvidence(ctx, after))
		}
		return fmt.Errorf("attach evidence: %w", err)
	}
	if pr, err = fetchBody(ctx, g, t); err != nil {
		return err
	}
	report := verifyEvidence(ctx, pr)
	if err := writeJSON(stdout, report); err != nil {
		return err
	}
	if !report.OK {
		return errors.New("evidence verification failed after attach")
	}
	return nil
}

// replaceEvidenceBlock drops every existing block and any stray evidence
// markers left by web edits, then appends the new block.
func replaceEvidenceBlock(body, block string) string {
	spans := evidenceSpans(body)
	for i := len(spans) - 1; i >= 0; i-- {
		body = body[:spans[i][0]] + body[spans[i][1]:]
	}
	body = evidenceStray.ReplaceAllString(body, "")
	return strings.TrimRight(body, "\n") + "\n\n" + block + "\n"
}

type imageCheck struct {
	Scenario    string `json:"scenario"`
	URL         string `json:"url"`
	Status      int    `json:"status,omitempty"`
	ContentType string `json:"content_type,omitempty"`
	OK          bool   `json:"ok"`
	Error       string `json:"error,omitempty"`
}

type evidenceReport struct {
	OK         bool         `json:"ok"`
	CaptureSHA string       `json:"capture_sha,omitempty"`
	HeadSHA    string       `json:"head_sha"`
	Current    bool         `json:"current"`
	Images     []imageCheck `json:"images"`
	Problems   []string     `json:"problems"`
}

// verifyEvidence re-reads the evidence block and fetches every image.
func verifyEvidence(ctx context.Context, pr *pullRequest) *evidenceReport {
	report := &evidenceReport{HeadSHA: pr.HeadRefOid, Images: []imageCheck{}, Problems: []string{}}
	block, ok := parseEvidenceBlock(pr.Body)
	if !ok {
		report.Problems = append(report.Problems, "no evidence block in the PR description")
		return report
	}
	report.CaptureSHA = block.CaptureSHA
	report.Current = block.CaptureSHA == pr.HeadRefOid
	if !report.Current {
		report.Problems = append(report.Problems, fmt.Sprintf("captured at %s, head is %s", short(block.CaptureSHA), short(pr.HeadRefOid)))
	}
	if len(block.Images) == 0 {
		report.Problems = append(report.Problems, "evidence block has no images")
	}
	token := ""
	for _, image := range block.Images {
		check := fetchImage(ctx, image, &token)
		if !check.OK {
			report.Problems = append(report.Problems, fmt.Sprintf("broken image %q: %s", image.Scenario, check.Error))
		}
		report.Images = append(report.Images, check)
	}
	report.OK = len(report.Problems) == 0
	return report
}

// fetchImage GETs an attachment anonymously, retrying github.com URLs with the
// gh token for private repositories.
func fetchImage(ctx context.Context, image evidenceImage, token *string) imageCheck {
	check := imageCheck{Scenario: image.Scenario, URL: image.URL}
	parsed, err := url.Parse(image.URL)
	if err != nil || parsed.Scheme != "https" || !attachmentHost(parsed) {
		check.Error = "not a GitHub attachment URL; not fetched"
		return check
	}
	client := &http.Client{Timeout: 30 * time.Second}
	get := func(auth string) (*http.Response, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, image.URL, nil)
		if err != nil {
			return nil, err
		}
		if auth != "" {
			req.Header.Set("Authorization", "token "+auth)
		}
		return client.Do(req)
	}
	resp, err := get("")
	if err == nil && parsed.Host == "github.com" && (resp.StatusCode != http.StatusOK || !strings.HasPrefix(resp.Header.Get("Content-Type"), "image/")) {
		_ = resp.Body.Close()
		if *token == "" {
			if out, tokenErr := (github{}).exec(ctx, nil, "auth", "token"); tokenErr == nil {
				*token = strings.TrimSpace(string(out))
			}
		}
		resp, err = get(*token)
	}
	if err != nil {
		check.Error = err.Error()
		return check
	}
	defer func() { _ = resp.Body.Close() }()
	_, readErr := io.Copy(io.Discard, io.LimitReader(resp.Body, maxImageBytes))
	check.Status = resp.StatusCode
	check.ContentType = resp.Header.Get("Content-Type")
	switch {
	case resp.StatusCode != http.StatusOK:
		check.Error = fmt.Sprintf("HTTP %d", resp.StatusCode)
	case readErr != nil:
		check.Error = "read: " + readErr.Error()
	case !strings.HasPrefix(check.ContentType, "image/"):
		check.Error = "content type " + check.ContentType
	default:
		check.OK = true
	}
	return check
}

// evidenceSpans finds each block as the last single-line opening marker before
// an end marker, so stray markers never widen a block over other text.
func evidenceSpans(body string) [][2]int {
	var spans [][2]int
	from := 0
	for {
		end := strings.Index(body[from:], evidenceEnd)
		if end < 0 {
			return spans
		}
		end += from
		if opens := evidenceOpen.FindAllStringIndex(body[from:end], -1); len(opens) > 0 {
			spans = append(spans, [2]int{from + opens[len(opens)-1][0], end + len(evidenceEnd)})
		}
		from = end + len(evidenceEnd)
	}
}

// attachmentHost limits fetches to GitHub's attachment hosts, since the
// description is editable text.
func attachmentHost(u *url.URL) bool {
	return (u.Host == "github.com" && strings.HasPrefix(u.Path, "/user-attachments/")) ||
		strings.HasSuffix(u.Host, ".githubusercontent.com")
}
