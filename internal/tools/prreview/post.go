package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// roundInput is the review-cycle owner's round record and verified findings.
type roundInput struct {
	Round               int            `json:"round"`
	BaseSHA             string         `json:"base_sha"`
	ReviewedSHA         string         `json:"reviewed_sha"`
	Phase               int            `json:"phase"`
	Provider            string         `json:"provider"`
	ImplementerProvider string         `json:"implementer_provider"`
	Sessions            []string       `json:"sessions"`
	Counts              map[string]int `json:"counts"`
	Signals             []string       `json:"signals"`
	Nits                []string       `json:"nits"`
	Summary             string         `json:"summary"`
	Findings            []findingInput `json:"findings"`
}

type findingInput struct {
	Severity  string `json:"severity"`
	Path      string `json:"path"`
	Line      int    `json:"line"`
	StartLine int    `json:"start_line,omitempty"`
	Title     string `json:"title"`
	Body      string `json:"body"`
}

var shaPattern = regexp.MustCompile(`^[0-9a-f]{40}$`)

// resolvesAuthority matches the only replies that may resolve a thread holding
// authority comments: a fix ("fixed in <sha>: <how>") or an in-place answer.
var resolvesAuthority = regexp.MustCompile(`(?i)^(fixed in [0-9a-f]{7,40}\b|answered\b)`)

var mentionPattern = regexp.MustCompile(`@([A-Za-z0-9])`)

func (in *roundInput) validate() error {
	var problems []string
	add := func(format string, args ...any) { problems = append(problems, fmt.Sprintf(format, args...)) }
	if in.Round < 1 {
		add("round must be >= 1")
	}
	if in.Phase < 1 {
		add("phase must be >= 1")
	}
	if !shaPattern.MatchString(in.BaseSHA) {
		add("base_sha must be a full commit SHA")
	}
	if !shaPattern.MatchString(in.ReviewedSHA) {
		add("reviewed_sha must be a full commit SHA")
	}
	if in.Provider == "" || in.ImplementerProvider == "" {
		add("provider and implementer_provider are required")
	}
	for i, f := range in.Findings {
		if f.Severity != "major" && f.Severity != "minor" {
			add("finding %d: severity must be major or minor (nits belong in the round record)", i+1)
		}
		if f.Path == "" || f.Line < 1 || f.StartLine < 0 || f.StartLine > f.Line {
			add("finding %d: path, line >= 1 and start_line <= line are required", i+1)
		}
		if strings.TrimSpace(f.Title) == "" || strings.TrimSpace(f.Body) == "" {
			add("finding %d: title and body are required", i+1)
		}
	}
	for _, reserved := range []string{"findings", "major", "minor", "nits"} {
		if _, ok := in.Counts[reserved]; ok {
			add("counts key %q is computed by the tool", reserved)
		}
	}
	if len(problems) > 0 {
		return errors.New("invalid round input: " + strings.Join(problems, "; "))
	}
	// Lint the rendered payloads so every published field is covered.
	if err := privacyLint("round record", in.record()); err != nil {
		return err
	}
	for i, f := range in.Findings {
		if err := privacyLint(fmt.Sprintf("finding %d", i+1), in.findingBody(i+1, f, true)+"\n"+f.Path); err != nil {
			return err
		}
	}
	return nil
}

func findingID(round, n int) string {
	return fmt.Sprintf("R%d-F%d", round, n)
}

func (in *roundInput) record() string {
	var b strings.Builder
	majors, minors := 0, 0
	for _, f := range in.Findings {
		if f.Severity == "major" {
			majors++
		} else {
			minors++
		}
	}
	fmt.Fprintf(&b, "### Review round %d · phase %d · %s\n\n", in.Round, in.Phase, in.Provider)
	b.WriteString("| | |\n|---|---|\n")
	fmt.Fprintf(&b, "| Base | `%s` |\n| Reviewed | `%s` |\n", in.BaseSHA, in.ReviewedSHA)
	fmt.Fprintf(&b, "| Implementer provider | %s |\n", in.ImplementerProvider)
	if len(in.Sessions) > 0 {
		fmt.Fprintf(&b, "| Sessions | %s |\n", strings.Join(in.Sessions, ", "))
	}
	fmt.Fprintf(&b, "| New verified findings | %d (major %d, minor %d) |\n", len(in.Findings), majors, minors)
	keys := make([]string, 0, len(in.Counts))
	for key := range in.Counts {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		fmt.Fprintf(&b, "| %s | %d |\n", key, in.Counts[key])
	}
	writeList := func(title string, items []string) {
		if len(items) == 0 {
			return
		}
		fmt.Fprintf(&b, "\n**%s**\n\n", title)
		for _, item := range items {
			fmt.Fprintf(&b, "- %s\n", item)
		}
	}
	writeList("Signals", in.Signals)
	writeList("Nits", in.Nits)
	if s := strings.TrimSpace(in.Summary); s != "" {
		b.WriteString("\n" + s + "\n")
	}
	counts := map[string]int{"findings": len(in.Findings), "major": majors, "minor": minors, "nits": len(in.Nits)}
	for key, value := range in.Counts {
		counts[key] = value
	}
	return withMarker(b.String(), marker{
		Kind: kindRound, Round: in.Round, BaseSHA: in.BaseSHA, ReviewedSHA: in.ReviewedSHA, Phase: in.Phase,
		Provider: in.Provider, ImplementerProvider: in.ImplementerProvider, Sessions: in.Sessions, Counts: counts, Signals: in.Signals,
	})
}

func (in *roundInput) findingBody(n int, f findingInput, fileLevel bool) string {
	id := findingID(in.Round, n)
	var b strings.Builder
	fmt.Fprintf(&b, "**%s** · %s · %s\n\n", id, f.Severity, strings.TrimSpace(f.Title))
	if fileLevel {
		if f.StartLine > 0 && f.StartLine != f.Line {
			fmt.Fprintf(&b, "Lines %d–%d (outside the diff hunks):\n\n", f.StartLine, f.Line)
		} else {
			fmt.Fprintf(&b, "Line %d (outside the diff hunks):\n\n", f.Line)
		}
	}
	b.WriteString(strings.TrimSpace(f.Body))
	fmt.Fprintf(&b, "\n\n<sub>Round %d · reviewed `%s`</sub>", in.Round, short(in.ReviewedSHA))
	return withMarker(b.String(), marker{Kind: kindFinding, Round: in.Round, Finding: id, Severity: f.Severity, ReviewedSHA: in.ReviewedSHA})
}

// diffLines maps each changed file to the right-side lines GitHub accepts for
// inline comments in the base...reviewed comparison. A nil set means the file
// is in the diff without a usable patch.
func diffLines(ctx context.Context, g github, t target, base, head string) (map[string]map[int]bool, bool, error) {
	var compare struct {
		Files []struct {
			Filename string `json:"filename"`
			Patch    string `json:"patch"`
		} `json:"files"`
	}
	if err := g.rest(ctx, "GET", fmt.Sprintf("repos/%s/compare/%s...%s?per_page=1", t.repo, base, head), nil, &compare); err != nil {
		return nil, false, fmt.Errorf("read diff %s...%s: %w", short(base), short(head), err)
	}
	files := map[string]map[int]bool{}
	for _, f := range compare.Files {
		files[f.Filename] = patchLines(f.Patch)
	}
	return files, len(compare.Files) >= 300, nil
}

var hunkHeader = regexp.MustCompile(`^@@ -\d+(?:,\d+)? \+(\d+)(?:,\d+)? @@`)

func patchLines(patch string) map[int]bool {
	if patch == "" {
		return nil
	}
	lines := map[int]bool{}
	right := 0
	for _, line := range strings.Split(patch, "\n") {
		if m := hunkHeader.FindStringSubmatch(line); m != nil {
			right, _ = strconv.Atoi(m[1])
			continue
		}
		if right == 0 || line == "" {
			continue
		}
		switch line[0] {
		case '+', ' ':
			lines[right] = true
			right++
		}
	}
	return lines
}

func inHunk(lines map[int]bool, f findingInput) bool {
	if lines == nil {
		return false
	}
	start := f.StartLine
	if start == 0 {
		start = f.Line
	}
	for line := start; line <= f.Line; line++ {
		if !lines[line] {
			return false
		}
	}
	return true
}

// lockPR serializes posting per PR across processes on this machine.
func lockPR(ctx context.Context, t target) (func(), error) {
	commonDir, err := gitOutput(ctx, "rev-parse", "--git-common-dir")
	if err != nil {
		return nil, fmt.Errorf("locate git common dir for the posting lock: %w", err)
	}
	dir := filepath.Join(commonDir, "prreview")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	name := fmt.Sprintf("%s-%s-%d.lock", t.owner(), t.name(), t.pr)
	file, err := os.OpenFile(filepath.Join(dir, name), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	// Poll a non-blocking lock so an interrupted waiter exits promptly.
	for {
		err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil {
			break
		}
		if !errors.Is(err, syscall.EWOULDBLOCK) {
			_ = file.Close()
			return nil, fmt.Errorf("lock PR: %w", err)
		}
		select {
		case <-ctx.Done():
			_ = file.Close()
			return nil, fmt.Errorf("lock PR: %w", ctx.Err())
		case <-time.After(200 * time.Millisecond):
		}
	}
	return func() {
		_ = syscall.Flock(int(file.Fd()), syscall.LOCK_UN)
		_ = file.Close()
	}, nil
}

type postedFinding struct {
	ID        string `json:"id"`
	Severity  string `json:"severity"`
	Placement string `json:"placement"`
	Posted    bool   `json:"posted"`
}

type postResult struct {
	Round       int             `json:"round"`
	ReviewedSHA string          `json:"reviewed_sha"`
	ReviewID    string          `json:"review_id,omitempty"`
	ReviewURL   string          `json:"review_url,omitempty"`
	Posted      bool            `json:"posted"`
	Findings    []postedFinding `json:"findings"`
}

func runPost(ctx context.Context, args []string, stdout io.Writer) error {
	var t target
	flags := newFlags("post", &t)
	input := flags.String("round-file", "", "round JSON file (\"-\" for stdin); see PACKAGE.md for the schema")
	if err := parseFlags(flags, args); err != nil {
		return err
	}
	if *input == "" {
		return errors.New("--round-file is required")
	}
	data, err := readText("round", "", *input)
	if err != nil {
		return err
	}
	var in roundInput
	decoder := json.NewDecoder(strings.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&in); err != nil {
		return fmt.Errorf("parse round file: %w", err)
	}
	if err := in.validate(); err != nil {
		return err
	}
	g := github{}
	if err := t.resolve(ctx, g, true); err != nil {
		return err
	}
	unlock, err := lockPR(ctx, t)
	if err != nil {
		return err
	}
	defer unlock()

	pr, err := g.fetchPR(ctx, t)
	if err != nil {
		return err
	}
	if err := noPendingReview(pr); err != nil {
		return err
	}
	if pr.State != "OPEN" {
		return fmt.Errorf("PR #%d is %s", pr.Number, strings.ToLower(pr.State))
	}
	// GitHub anchors review comments to the PR diff for commit_id, so place
	// findings against the PR base rather than the record's base_sha.
	files, truncated, err := diffLines(ctx, g, t, pr.BaseRefOid, in.ReviewedSHA)
	if err != nil {
		return err
	}
	type placement struct {
		inline bool
	}
	placements := make([]placement, len(in.Findings))
	for i, f := range in.Findings {
		lines, inDiff := files[f.Path]
		if !inDiff && truncated {
			return fmt.Errorf("finding %d: %s is not in the first 300 files GitHub lists for this diff; post it in the round record", i+1, f.Path)
		}
		if !inDiff {
			return fmt.Errorf("finding %d: %s is not in the PR diff at %s; report it in the round record instead", i+1, f.Path, short(in.ReviewedSHA))
		}
		placements[i] = placement{inline: inHunk(lines, f)}
	}

	result := postResult{Round: in.Round, ReviewedSHA: in.ReviewedSHA, Findings: []postedFinding{}}
	existingFindings := map[string]bool{}
	for _, thread := range pr.Threads {
		if len(thread.Comments.Nodes) == 0 {
			continue
		}
		first := thread.Comments.Nodes[0]
		if m, ok := parseMarker(first.Body); ok && m.Kind == kindFinding && first.login() == pr.Viewer {
			existingFindings[m.Finding] = true
		}
	}
	for _, r := range pr.Reviews {
		if m, ok := parseMarker(r.Body); ok && m.Kind == kindRound && m.Round == in.Round && r.login() == pr.Viewer {
			if m.ReviewedSHA != in.ReviewedSHA || m.BaseSHA != in.BaseSHA || m.Phase != in.Phase || m.Provider != in.Provider {
				return fmt.Errorf("round %d is already posted for a different record (reviewed %s, phase %d, %s); use a new round number", in.Round, short(m.ReviewedSHA), m.Phase, m.Provider)
			}
			result.ReviewID, result.ReviewURL = r.ID, r.URL
		}
	}

	if result.ReviewID == "" {
		type reviewComment struct {
			Path      string `json:"path"`
			Line      int    `json:"line"`
			Side      string `json:"side"`
			StartLine int    `json:"start_line,omitempty"`
			StartSide string `json:"start_side,omitempty"`
			Body      string `json:"body"`
		}
		comments := []reviewComment{}
		for i, f := range in.Findings {
			if !placements[i].inline {
				continue
			}
			c := reviewComment{Path: f.Path, Line: f.Line, Side: "RIGHT", Body: in.findingBody(i+1, f, false)}
			if f.StartLine > 0 && f.StartLine < f.Line {
				c.StartLine, c.StartSide = f.StartLine, "RIGHT"
			}
			comments = append(comments, c)
		}
		var created struct {
			NodeID  string `json:"node_id"`
			HTMLURL string `json:"html_url"`
		}
		body := map[string]any{"commit_id": in.ReviewedSHA, "event": "COMMENT", "body": in.record(), "comments": comments}
		if err := g.rest(ctx, "POST", fmt.Sprintf("repos/%s/pulls/%d/reviews", t.repo, t.pr), body, &created); err != nil {
			return fmt.Errorf("post round %d: %w", in.Round, err)
		}
		result.ReviewID, result.ReviewURL, result.Posted = created.NodeID, created.HTMLURL, true
		for i, f := range in.Findings {
			if placements[i].inline {
				existingFindings[findingID(in.Round, i+1)] = true
				result.Findings = append(result.Findings, postedFinding{ID: findingID(in.Round, i+1), Severity: f.Severity, Placement: "inline", Posted: true})
			}
		}
	} else {
		// A posted round is immutable; inline findings it lacks mean the
		// round file changed after posting.
		for i, f := range in.Findings {
			if !placements[i].inline {
				continue
			}
			id := findingID(in.Round, i+1)
			if !existingFindings[id] {
				return fmt.Errorf("round %d is already posted without inline finding %s; post new findings in a new round", in.Round, id)
			}
			result.Findings = append(result.Findings, postedFinding{ID: id, Severity: f.Severity, Placement: "inline"})
		}
	}
	for i, f := range in.Findings {
		id := findingID(in.Round, i+1)
		if placements[i].inline {
			continue
		}
		pf := postedFinding{ID: id, Severity: f.Severity, Placement: "file"}
		if !existingFindings[id] {
			body := map[string]any{"commit_id": in.ReviewedSHA, "path": f.Path, "subject_type": "file", "body": in.findingBody(i+1, f, true)}
			if err := g.rest(ctx, "POST", fmt.Sprintf("repos/%s/pulls/%d/comments", t.repo, t.pr), body, nil); err != nil {
				return fmt.Errorf("post %s: %w", id, err)
			}
			pf.Posted = true
		}
		result.Findings = append(result.Findings, pf)
	}
	return writeJSON(stdout, result)
}

// runReply posts one marked reply: on a review thread (optionally resolving or
// reopening it), as an acknowledgement quoting a timeline comment or review,
// or as a PR-level note. Repeating the same reply is a no-op.
func runReply(ctx context.Context, args []string, stdout io.Writer) error {
	var t target
	flags := newFlags("reply", &t)
	threadRef := flags.String("thread", "", "review thread node ID or finding ID (R<round>-F<n>)")
	ackRef := flags.String("ack", "", "node ID of a timeline comment or review to acknowledge with a quoting reply")
	text := flags.String("body", "", "reply text")
	file := flags.String("body-file", "", "reply text file (\"-\" for stdin)")
	resolve := flags.Bool("resolve", false, "resolve the thread after replying")
	reopen := flags.Bool("reopen", false, "reopen the thread before replying")
	key := flags.String("key", "", "idempotency key (default: hash of target, its latest non-agent edit, and text)")
	if err := parseFlags(flags, args); err != nil {
		return err
	}
	body, err := readText("body", *text, *file)
	if err != nil {
		return err
	}
	body = strings.TrimSpace(body)
	switch {
	case body == "":
		return errors.New("reply text is required")
	case *threadRef != "" && *ackRef != "":
		return errors.New("pass either --thread or --ack")
	case (*resolve || *reopen) && *threadRef == "":
		return errors.New("--resolve and --reopen need --thread")
	case *resolve && *reopen:
		return errors.New("pass either --resolve or --reopen")
	}
	if err := privacyLint("reply", body+"\n"+*key); err != nil {
		return err
	}
	g := github{}
	if err := t.resolve(ctx, g, true); err != nil {
		return err
	}
	unlock, err := lockPR(ctx, t)
	if err != nil {
		return err
	}
	defer unlock()
	pr, err := g.fetchPR(ctx, t)
	if err != nil {
		return err
	}
	if err := noPendingReview(pr); err != nil {
		return err
	}
	auth := resolveAuthority(pr)
	// The default key covers the target's latest non-agent content, so new or
	// edited feedback gets a fresh reply even with the same text.
	defaultKey := func(targetID string, version time.Time) {
		if *key == "" {
			*key = shortHash(targetID + "\x00" + version.Format(time.RFC3339Nano) + "\x00" + body)
		}
	}
	alreadyPosted := func(comments []comment) bool {
		for _, c := range comments {
			if m, ok := parseMarker(c.Body); ok && m.Key == *key && classify(c, pr.Viewer, auth) == originAgent {
				return true
			}
		}
		return false
	}
	result := map[string]any{}

	if *threadRef != "" {
		thread, err := findThread(pr, *threadRef)
		if err != nil {
			return err
		}
		var latest time.Time
		for _, c := range thread.Comments.Nodes {
			if classify(c, pr.Viewer, auth) != originAgent && c.version().After(latest) {
				latest = c.version()
			}
		}
		defaultKey(thread.ID, latest)
		result["key"], result["thread"] = *key, thread.ID
		if *resolve && !resolvesAuthority.MatchString(body) {
			for _, c := range thread.Comments.Nodes {
				if classify(c, pr.Viewer, auth) == originAuthority {
					return errors.New("threads with authority comments resolve only with a reply starting \"fixed in <sha>:\" or \"answered\"; otherwise reply and leave them open")
				}
			}
		}
		if *reopen && thread.IsResolved {
			if err := g.graphql(ctx, `mutation($id:ID!){unresolveReviewThread(input:{threadId:$id}){thread{id}}}`, map[string]any{"id": thread.ID}, nil); err != nil {
				return fmt.Errorf("reopen thread: %w", err)
			}
		}
		posted := false
		if !alreadyPosted(thread.Comments.Nodes) {
			full := withMarker(body, marker{Kind: kindReply, Key: *key})
			if err := g.graphql(ctx, `mutation($id:ID!,$body:String!){addPullRequestReviewThreadReply(input:{pullRequestReviewThreadId:$id,body:$body}){comment{id}}}`,
				map[string]any{"id": thread.ID, "body": full}, nil); err != nil {
				return fmt.Errorf("reply on thread: %w", err)
			}
			posted = true
		}
		// A retried reply whose thread was reopened since must not undo the reopen.
		if *resolve && !thread.IsResolved && posted {
			if err := g.graphql(ctx, `mutation($id:ID!){resolveReviewThread(input:{threadId:$id}){thread{id}}}`, map[string]any{"id": thread.ID}, nil); err != nil {
				return fmt.Errorf("resolve thread: %w", err)
			}
		}
		result["posted"] = posted
		result["resolved"] = (*resolve && posted) || (thread.IsResolved && !*reopen)
		return writeJSON(stdout, result)
	}

	var m marker
	full := body
	if *ackRef != "" {
		acked, err := findAckTarget(pr, *ackRef)
		if err != nil {
			return err
		}
		if classify(acked, pr.Viewer, auth) != originAuthority {
			return fmt.Errorf("%s is not an authority comment; only authority comments are acknowledged", *ackRef)
		}
		defaultKey(acked.ID, acked.version())
		m = marker{Kind: kindAck, Ack: *ackRef, Key: *key}
		full = quote(acked.Body) + "\n\n" + body
		result["ack"] = *ackRef
	} else {
		defaultKey(pr.HeadRefOid, time.Time{})
		m = marker{Kind: kindNote, Key: *key}
	}
	result["key"] = *key
	posted := false
	if !alreadyPosted(pr.Comments) {
		if err := g.rest(ctx, "POST", fmt.Sprintf("repos/%s/issues/%d/comments", t.repo, t.pr), map[string]any{"body": withMarker(full, m)}, nil); err != nil {
			return fmt.Errorf("post comment: %w", err)
		}
		posted = true
	}
	result["posted"] = posted
	return writeJSON(stdout, result)
}

func findThread(pr *pullRequest, ref string) (reviewThread, error) {
	for _, thread := range pr.Threads {
		if thread.ID == ref {
			return thread, nil
		}
		if len(thread.Comments.Nodes) > 0 {
			first := thread.Comments.Nodes[0]
			if m, ok := parseMarker(first.Body); ok && m.Kind == kindFinding && m.Finding == ref && first.login() == pr.Viewer {
				return thread, nil
			}
		}
	}
	return reviewThread{}, fmt.Errorf("thread %q not found on PR #%d", ref, pr.Number)
}

func findAckTarget(pr *pullRequest, id string) (comment, error) {
	for _, c := range pr.Comments {
		if c.ID == id {
			return c, nil
		}
	}
	for _, r := range pr.Reviews {
		if r.ID == id {
			return r.comment, nil
		}
	}
	return comment{}, fmt.Errorf("timeline comment or review %q not found on PR #%d", id, pr.Number)
}

// quote renders the first lines of an acknowledged comment as a blockquote.
func quote(body string) string {
	// A zero-width space after @ keeps quoted mentions from notifying again.
	lines := strings.Split(mentionPattern.ReplaceAllString(stripMarkers(body), "@\u200b$1"), "\n")
	const maxLines = 6
	if len(lines) > maxLines {
		lines = append(lines[:maxLines], "…")
	}
	var b bytes.Buffer
	for i, line := range lines {
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString("> " + line)
	}
	return b.String()
}

// noPendingReview refuses to post while the shared account has a pending
// draft review: GitHub allows one per user and may fold replies into it.
func noPendingReview(pr *pullRequest) error {
	for _, r := range pr.Reviews {
		if r.State == "PENDING" && r.login() == pr.Viewer {
			return fmt.Errorf("account %s has a pending draft review on PR #%d; submit or discard it before agents post", pr.Viewer, pr.Number)
		}
	}
	return nil
}
