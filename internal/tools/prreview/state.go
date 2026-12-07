package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strings"
	"time"
)

const (
	originAgent     = "agent"
	originAuthority = "authority"
	originOther     = "other"
)

type authority struct {
	Login  string `json:"login,omitempty"`
	Source string `json:"source,omitempty"`
	Error  string `json:"error,omitempty"`
}

// resolveAuthority returns the human authority: the owner of the PR's base
// repository when it is a user. Organization-owned repositories fail closed.
func resolveAuthority(pr *pullRequest) authority {
	if pr.OwnerType == "User" && pr.OwnerLogin != "" {
		return authority{Login: pr.OwnerLogin, Source: "repository owner"}
	}
	return authority{Error: fmt.Sprintf("repository owner %q has type %s; no human authority without a committed allowlist", pr.OwnerLogin, pr.OwnerType)}
}

// classify tells agent posts (marked and made by the gh viewer) from the
// authority's comments and everything else.
func classify(c comment, viewer string, auth authority) string {
	if _, ok := parseMarker(c.Body); ok && c.login() == viewer {
		return originAgent
	}
	if auth.Login != "" && c.login() == auth.Login {
		return originAuthority
	}
	return originOther
}

type commentDigest struct {
	ID        string     `json:"id"`
	Kind      string     `json:"kind"`
	Origin    string     `json:"origin"`
	Marker    *marker    `json:"marker,omitempty"`
	Body      string     `json:"body"`
	CreatedAt time.Time  `json:"created_at"`
	EditedAt  *time.Time `json:"edited_at,omitempty"`
	URL       string     `json:"url,omitempty"`
}

type threadDigest struct {
	ID            string          `json:"id"`
	Finding       string          `json:"finding,omitempty"`
	Severity      string          `json:"severity,omitempty"`
	Origin        string          `json:"origin"`
	Resolved      bool            `json:"resolved"`
	Outdated      bool            `json:"outdated"`
	Path          string          `json:"path"`
	Line          *int            `json:"line,omitempty"`
	Comments      []commentDigest `json:"comments"`
	OtherComments int             `json:"other_comments"`
}

type roundDigest struct {
	marker
	ReviewID string    `json:"review_id"`
	URL      string    `json:"url"`
	PostedAt time.Time `json:"posted_at"`
	Body     string    `json:"body"`
}

type unacknowledged struct {
	ID      string    `json:"id"`
	Kind    string    `json:"kind"`
	Thread  string    `json:"thread,omitempty"`
	Version time.Time `json:"version"`
	URL     string    `json:"url,omitempty"`
}

type digest struct {
	Repo           string           `json:"repo"`
	PR             int              `json:"pr"`
	URL            string           `json:"url"`
	Title          string           `json:"title"`
	State          string           `json:"state"`
	Draft          bool             `json:"draft"`
	HeadRef        string           `json:"head_ref"`
	HeadSHA        string           `json:"head_sha"`
	BaseRef        string           `json:"base_ref"`
	BaseSHA        string           `json:"base_ref_sha"`
	Labels         []string         `json:"labels"`
	CI             string           `json:"ci"`
	Mergeable      string           `json:"mergeable"`
	MergeState     string           `json:"merge_state"`
	MergedAt       *time.Time       `json:"merged_at,omitempty"`
	MergedBy       string           `json:"merged_by,omitempty"`
	MergeCommit    string           `json:"merge_commit,omitempty"`
	Viewer         string           `json:"viewer"`
	Authority      authority        `json:"authority"`
	Fingerprint    string           `json:"diff_fingerprint,omitempty"`
	Description    string           `json:"description"`
	Rounds         []roundDigest    `json:"rounds"`
	Threads        []threadDigest   `json:"threads"`
	Comments       []commentDigest  `json:"comments"`
	OtherComments  int              `json:"other_comments"`
	Unacknowledged []unacknowledged `json:"unacknowledged"`
	Evidence       *evidenceBlock   `json:"evidence,omitempty"`
	Reconcile      *reconcileReport `json:"reconcile,omitempty"`
}

func newCommentDigest(c comment, kind, origin string) commentDigest {
	d := commentDigest{ID: c.ID, Kind: kind, Origin: origin, Body: stripMarkers(c.Body), CreatedAt: c.CreatedAt, EditedAt: c.LastEditedAt, URL: c.URL}
	if origin == originAgent {
		m, _ := parseMarker(c.Body)
		d.Marker = &m
	}
	return d
}

// buildDigest filters the PR down to agent records and the authority's
// comments; everything else is only counted.
func buildDigest(pr *pullRequest) *digest {
	auth := resolveAuthority(pr)
	d := &digest{
		Repo: pr.Repo.repo, PR: pr.Number, URL: pr.URL, Title: pr.Title, State: pr.State, Draft: pr.IsDraft,
		HeadRef: pr.HeadRefName, HeadSHA: pr.HeadRefOid, BaseRef: pr.BaseRefName, BaseSHA: pr.BaseRefOid,
		Labels: pr.Labels, CI: pr.ci(), Mergeable: pr.Mergeable, MergeState: pr.MergeStateStatus,
		MergedAt: pr.MergedAt, MergedBy: pr.MergedBy, MergeCommit: pr.MergeCommit,
		Viewer: pr.Viewer, Authority: auth, Description: stripMarkers(pr.Body),
		Rounds: []roundDigest{}, Threads: []threadDigest{}, Comments: []commentDigest{}, Unacknowledged: []unacknowledged{},
	}
	if block, ok := parseEvidenceBlock(pr.Body); ok {
		d.Evidence = &block
	}
	for _, r := range pr.Reviews {
		origin := classify(r.comment, pr.Viewer, auth)
		m, _ := parseMarker(r.Body)
		switch {
		case origin == originAgent && m.Kind == kindRound:
			d.Rounds = append(d.Rounds, roundDigest{marker: m, ReviewID: r.ID, URL: r.URL, PostedAt: r.CreatedAt, Body: stripMarkers(r.Body)})
		case origin == originAuthority && strings.TrimSpace(r.Body) != "":
			d.Comments = append(d.Comments, newCommentDigest(r.comment, "review", origin))
		case origin == originOther && strings.TrimSpace(r.Body) != "":
			d.OtherComments++
		}
	}
	sort.SliceStable(d.Rounds, func(i, j int) bool { return d.Rounds[i].Round < d.Rounds[j].Round })
	for _, c := range pr.Comments {
		switch origin := classify(c, pr.Viewer, auth); origin {
		case originOther:
			d.OtherComments++
		default:
			d.Comments = append(d.Comments, newCommentDigest(c, "timeline", origin))
		}
	}
	for _, t := range pr.Threads {
		td := threadDigest{ID: t.ID, Resolved: t.IsResolved, Outdated: t.IsOutdated, Path: t.Path, Line: t.Line, Comments: []commentDigest{}, Origin: originOther}
		for i, c := range t.Comments.Nodes {
			origin := classify(c, pr.Viewer, auth)
			if i == 0 {
				td.Origin = origin
				if m, ok := parseMarker(c.Body); ok && origin == originAgent && m.Kind == kindFinding {
					td.Finding, td.Severity = m.Finding, m.Severity
				}
			}
			if origin == originOther {
				td.OtherComments++
				continue
			}
			td.Comments = append(td.Comments, newCommentDigest(c, "thread", origin))
		}
		d.Threads = append(d.Threads, td)
	}
	d.Unacknowledged = unacknowledgedItems(pr, auth)
	return d
}

// unacknowledgedItems lists authority comments that are new or edited since
// their last agent acknowledgement: a later agent reply in the same thread, or
// a later agent ack comment naming the timeline comment or review.
func unacknowledgedItems(pr *pullRequest, auth authority) []unacknowledged {
	items := []unacknowledged{}
	if auth.Login == "" {
		return items
	}
	for _, t := range pr.Threads {
		for i, c := range t.Comments.Nodes {
			if classify(c, pr.Viewer, auth) != originAuthority {
				continue
			}
			acked := false
			for _, later := range t.Comments.Nodes[i+1:] {
				if classify(later, pr.Viewer, auth) == originAgent && !later.CreatedAt.Before(c.version()) {
					acked = true
					break
				}
			}
			if !acked {
				items = append(items, unacknowledged{ID: c.ID, Kind: "thread", Thread: t.ID, Version: c.version(), URL: c.URL})
			}
		}
	}
	acks := map[string][]time.Time{}
	for _, c := range pr.Comments {
		if m, ok := parseMarker(c.Body); ok && m.Kind == kindAck && classify(c, pr.Viewer, auth) == originAgent {
			acks[m.Ack] = append(acks[m.Ack], c.CreatedAt)
		}
	}
	isAcked := func(c comment) bool {
		for _, at := range acks[c.ID] {
			if !at.Before(c.version()) {
				return true
			}
		}
		return false
	}
	for _, c := range pr.Comments {
		if classify(c, pr.Viewer, auth) == originAuthority && !isAcked(c) {
			items = append(items, unacknowledged{ID: c.ID, Kind: "timeline", Version: c.version(), URL: c.URL})
		}
	}
	for _, r := range pr.Reviews {
		if classify(r.comment, pr.Viewer, auth) == originAuthority && strings.TrimSpace(r.Body) != "" && !isAcked(r.comment) {
			items = append(items, unacknowledged{ID: r.ID, Kind: "review", Version: r.version(), URL: r.URL})
		}
	}
	return items
}

// diffFingerprint hashes the branch diff between the fetched base and head
// commits without line offsets and blob IDs, so an update from main that leaves
// the PR's own hunks intact keeps it.
func diffFingerprint(ctx context.Context, g github, pr *pullRequest) (string, error) {
	diff, err := g.raw(ctx, fmt.Sprintf("repos/%s/compare/%s...%s", pr.Repo.repo, pr.BaseRefOid, pr.HeadRefOid), "application/vnd.github.diff")
	if err != nil {
		return "", fmt.Errorf("read PR diff: %w", err)
	}
	return normalizedDiffHash(bytes.NewReader(diff))
}

var (
	fingerprintLine = regexp.MustCompile(`^(diff --git |[-+ ]|rename (from|to) |(old|new) mode |new file mode |deleted file mode )`)
	indexLine       = regexp.MustCompile(`^index [0-9a-f]+\.\.([0-9a-f]+)`)
	// Hunk headers keep their section heading but drop line offsets, which
	// shift whenever main changes earlier lines of the file.
	hunkOffsets = regexp.MustCompile(`^@@ -\d+(,\d+)? \+\d+(,\d+)? @@`)
)

func normalizedDiffHash(diff io.Reader) (string, error) {
	hash := sha256.New()
	scanner := bufio.NewScanner(diff)
	scanner.Buffer(make([]byte, 1024*1024), 64*1024*1024)
	var postImage []byte
	for scanner.Scan() {
		line := scanner.Bytes()
		switch {
		case bytes.HasPrefix(line, []byte("index ")):
			if m := indexLine.FindSubmatch(line); m != nil {
				postImage = append(postImage[:0], m[1]...)
			}
		case bytes.HasPrefix(line, []byte("Binary files ")):
			// Binary diffs carry no content lines; the post-image blob stands in.
			hash.Write(line)
			hash.Write([]byte(" " + string(postImage) + "\n"))
		case hunkOffsets.Match(line):
			hash.Write(hunkOffsets.ReplaceAll(line, []byte("@@")))
			hash.Write([]byte{'\n'})
		case fingerprintLine.Match(line):
			if bytes.HasPrefix(line, []byte("diff --git ")) {
				postImage = postImage[:0]
			}
			hash.Write(line)
			hash.Write([]byte{'\n'})
		}
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}
	return "sha256:" + hex.EncodeToString(hash.Sum(nil)), nil
}

type reconcileReport struct {
	Ready    bool            `json:"ready"`
	Problems []string        `json:"problems"`
	Evidence *evidenceReport `json:"evidence,omitempty"`
}

var uiImpactYes = regexp.MustCompile(`(?im)UI impact\W*yes\b`)

// reconcile re-reads GitHub-derived facts that must hold before a PR is
// marked ready.
func reconcile(ctx context.Context, pr *pullRequest, d *digest) *reconcileReport {
	report := &reconcileReport{Problems: []string{}}
	problem := func(format string, args ...any) {
		report.Problems = append(report.Problems, fmt.Sprintf(format, args...))
	}
	if pr.State != "OPEN" {
		problem("PR is %s", strings.ToLower(pr.State))
	}
	if d.Authority.Login == "" {
		problem("no human authority: %s", d.Authority.Error)
	}
	if len(d.Rounds) == 0 {
		problem("no review round posted")
	} else if last := d.Rounds[len(d.Rounds)-1]; last.ReviewedSHA != pr.HeadRefOid {
		problem("head %s differs from last reviewed SHA %s (round %d)", short(pr.HeadRefOid), short(last.ReviewedSHA), last.Round)
	}
	if ci := pr.ci(); ci != "SUCCESS" {
		problem("CI on head is %s", ci)
	}
	if d.Evidence != nil || uiImpactYes.MatchString(pr.Body) {
		report.Evidence = verifyEvidence(ctx, pr)
		for _, p := range report.Evidence.Problems {
			problem("evidence: %s", p)
		}
	}
	if n := len(d.Unacknowledged); n > 0 {
		problem("%d authority comment(s) unacknowledged", n)
	}
	open := 0
	for _, t := range d.Threads {
		if !t.Resolved {
			open++
		}
	}
	if open > 0 {
		problem("%d review thread(s) unresolved", open)
	}
	report.Ready = len(report.Problems) == 0
	return report
}

func short(sha string) string {
	if len(sha) > 12 {
		return sha[:12]
	}
	return sha
}

func runState(ctx context.Context, args []string, stdout io.Writer) error {
	var t target
	flags := newFlags("state", &t)
	withReconcile := flags.Bool("reconcile", false, "add the ready check: reviewed head, CI, evidence, acknowledgements, open threads")
	if err := parseFlags(flags, args); err != nil {
		return err
	}
	g := github{}
	if err := t.resolve(ctx, g, true); err != nil {
		return err
	}
	pr, err := g.fetchPR(ctx, t)
	if err != nil {
		return err
	}
	d := buildDigest(pr)
	if pr.State == "OPEN" {
		if d.Fingerprint, err = diffFingerprint(ctx, g, pr); err != nil {
			return err
		}
	}
	if *withReconcile {
		d.Reconcile = reconcile(ctx, pr, d)
	}
	return writeJSON(stdout, d)
}
