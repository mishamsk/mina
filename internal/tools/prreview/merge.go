package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
	"time"
)

const (
	labelApproved          = "approved"
	labelNotCrossReviewed  = "not-cross-reviewed"
	approvalRecordHeadline = "Approval recorded"
)

// runApprove records an approval given in chat or bb. GitHub reviews are
// never read as approvals; this record is the only one the merge guard uses.
func runApprove(ctx context.Context, args []string, stdout io.Writer) error {
	var t target
	flags := newFlags("approve", &t)
	head := flags.String("head", "", "full head SHA the authority approved, or the updated head with --carry (required)")
	carry := flags.Bool("carry", false, "carry the latest approval to the head after a simple update from main (no logical conflicts reapplied, tests pass)")
	text := flags.String("note", "", "where and when the authority approved, or with --carry why the update was simple")
	file := flags.String("note-file", "", "note file (\"-\" for stdin)")
	if err := parseFlags(flags, args); err != nil {
		return err
	}
	note, err := readText("note", *text, *file)
	if err != nil {
		return err
	}
	if note = strings.TrimSpace(note); note == "" {
		return errors.New("--note is required")
	}
	if !shaPattern.MatchString(*head) {
		return errors.New("--head must be the full SHA the authority approved")
	}
	if err := privacyLint("approval note", note); err != nil {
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
	if pr.State != "OPEN" {
		return fmt.Errorf("PR #%d is %s", pr.Number, strings.ToLower(pr.State))
	}
	if *head != pr.HeadRefOid {
		return fmt.Errorf("approved head %s is not the PR head %s; ask the authority to approve the current head", short(*head), short(pr.HeadRefOid))
	}
	if err := g.rest(ctx, "GET", fmt.Sprintf("repos/%s/labels/%s", t.repo, labelApproved), nil, nil); err != nil {
		return fmt.Errorf("label %q must exist in the repository: %w", labelApproved, err)
	}
	fingerprint, err := diffFingerprint(ctx, g, pr)
	if err != nil {
		return err
	}
	body := fmt.Sprintf("**%s** for head `%s`, diff `%s`.\n\n%s", approvalRecordHeadline, short(pr.HeadRefOid), strings.TrimPrefix(fingerprint, "sha256:")[:16], note)
	m := marker{Kind: kindApproval, HeadSHA: pr.HeadRefOid, Fingerprint: fingerprint}
	if *carry {
		// A simple update from main keeps the authority's approval; the caller
		// judged that no logical conflict was reapplied and tests pass.
		prior := latestApproval(pr)
		if prior == nil {
			return errors.New("--carry needs an earlier approval record")
		}
		if prior.HeadSHA == pr.HeadRefOid {
			return fmt.Errorf("the approval already covers head %s", short(pr.HeadRefOid))
		}
		m.CarriedFrom = prior.HeadSHA
		body = fmt.Sprintf("**%s** carried from `%s` to head `%s` after a simple update, diff `%s`.\n\n%s", approvalRecordHeadline, short(prior.HeadSHA), short(pr.HeadRefOid), strings.TrimPrefix(fingerprint, "sha256:")[:16], note)
	}
	if err := g.rest(ctx, "POST", fmt.Sprintf("repos/%s/issues/%d/comments", t.repo, t.pr), map[string]any{"body": withMarker(body, m)}, nil); err != nil {
		return fmt.Errorf("post approval record: %w", err)
	}
	if err := g.rest(ctx, "POST", fmt.Sprintf("repos/%s/issues/%d/labels", t.repo, t.pr), map[string]any{"labels": []string{labelApproved}}, nil); err != nil {
		return fmt.Errorf("add %s label: %w", labelApproved, err)
	}
	return writeJSON(stdout, map[string]any{"pr": pr.Number, "head_sha": pr.HeadRefOid, "diff_fingerprint": fingerprint})
}

// httpRefusal matches gh's report of a 4xx API response.
var httpRefusal = regexp.MustCompile(`\(HTTP 4\d\d\)`)

type mergeReport struct {
	PR          int      `json:"pr"`
	HeadSHA     string   `json:"head_sha"`
	Fingerprint string   `json:"diff_fingerprint,omitempty"`
	Approval    *marker  `json:"approval,omitempty"`
	Problems    []string `json:"problems"`
	Merged      bool     `json:"merged"`
	MergeSHA    string   `json:"merge_sha,omitempty"`
}

// runMerge squash-merges a PR only when every guard holds.
func runMerge(ctx context.Context, args []string, stdout io.Writer) error {
	var t target
	flags := newFlags("merge", &t)
	dryRun := flags.Bool("dry-run", false, "check the guards without merging")
	if err := parseFlags(flags, args); err != nil {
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
	report, err := mergeGuards(ctx, g, pr)
	if err != nil {
		return err
	}
	if len(report.Problems) > 0 || *dryRun {
		if err := writeJSON(stdout, report); err != nil {
			return err
		}
		if len(report.Problems) > 0 {
			return errors.New("merge refused")
		}
		return nil
	}

	// The intent record lets watch tell this merge from an external one.
	intent := withMarker(fmt.Sprintf("Merging head `%s` on the recorded approval.", short(pr.HeadRefOid)), marker{Kind: kindMerge, HeadSHA: pr.HeadRefOid})
	var posted struct {
		ID int64 `json:"id"`
	}
	if err := g.rest(ctx, "POST", fmt.Sprintf("repos/%s/issues/%d/comments", t.repo, t.pr), map[string]any{"body": intent}, &posted); err != nil {
		return fmt.Errorf("post merge intent: %w", err)
	}
	var merged struct {
		SHA    string `json:"sha"`
		Merged bool   `json:"merged"`
	}
	mergeBody := map[string]any{"merge_method": "squash", "sha": pr.HeadRefOid}
	if err := g.rest(ctx, "PUT", fmt.Sprintf("repos/%s/pulls/%d/merge", t.repo, t.pr), mergeBody, &merged); err != nil {
		// Only a clear refusal (HTTP 4xx) proves the merge did not start; an
		// interrupted or transport failure keeps the intent so a merge that
		// still lands is attributed to the factory.
		if ctx.Err() != nil || !httpRefusal.MatchString(err.Error()) {
			return fmt.Errorf("merge: %w; outcome unknown, the merge intent was kept", err)
		}
		cleanup, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		var state struct {
			Merged         bool   `json:"merged"`
			MergeCommitSHA string `json:"merge_commit_sha"`
		}
		if checkErr := g.rest(cleanup, "GET", fmt.Sprintf("repos/%s/pulls/%d", t.repo, t.pr), nil, &state); checkErr != nil {
			return fmt.Errorf("merge: %w; outcome unknown and the merge intent was kept: %v", err, checkErr)
		}
		if state.Merged {
			report.Merged, report.MergeSHA = true, state.MergeCommitSHA
			return writeJSON(stdout, report)
		}
		if delErr := g.rest(cleanup, "DELETE", fmt.Sprintf("repos/%s/issues/comments/%d", t.repo, posted.ID), nil, nil); delErr != nil {
			return fmt.Errorf("merge: %w; delete merge intent: %v", err, delErr)
		}
		return fmt.Errorf("merge: %w", err)
	}
	report.Merged, report.MergeSHA = merged.Merged, merged.SHA
	return writeJSON(stdout, report)
}

func mergeGuards(ctx context.Context, g github, pr *pullRequest) (*mergeReport, error) {
	report := &mergeReport{PR: pr.Number, HeadSHA: pr.HeadRefOid, Problems: []string{}}
	problem := func(format string, args ...any) {
		report.Problems = append(report.Problems, fmt.Sprintf(format, args...))
	}
	if pr.State != "OPEN" {
		problem("PR is %s", strings.ToLower(pr.State))
		return report, nil
	}
	auth := resolveAuthority(pr)
	if auth.Login == "" {
		problem("no human authority: %s", auth.Error)
	}
	if pr.IsDraft {
		problem("PR is a draft")
	}
	if pr.IsCrossRepository {
		problem("external PRs stay out of the factory")
	}
	if pr.hasLabel(labelNotCrossReviewed) {
		problem("PR is labelled %s", labelNotCrossReviewed)
	}
	var err error
	if report.Fingerprint, err = diffFingerprint(ctx, g, pr); err != nil {
		return nil, err
	}
	report.Approval = latestApproval(pr)
	switch {
	case report.Approval == nil:
		problem("no recorded approval")
	case report.Approval.Fingerprint != report.Fingerprint && !simplyUpdated(pr, report.Approval.HeadSHA)[pr.HeadRefOid]:
		problem("branch diff changed since the approval at %s; renew it, or record a simple update", short(report.Approval.HeadSHA))
	}
	if ci := pr.ci(); ci != "SUCCESS" {
		problem("CI on head is %s", ci)
	}
	if pr.Mergeable != "MERGEABLE" {
		problem("mergeable state is %s", pr.Mergeable)
	}
	var compare struct {
		BehindBy int `json:"behind_by"`
	}
	if err := g.rest(ctx, "GET", fmt.Sprintf("repos/%s/compare/%s...%s?per_page=1", pr.Repo.repo, pr.BaseRefName, pr.HeadRefOid), nil, &compare); err != nil {
		return nil, err
	}
	if compare.BehindBy > 0 {
		problem("branch is %d commit(s) behind %s", compare.BehindBy, pr.BaseRefName)
	}
	open := 0
	for _, thread := range pr.Threads {
		if !thread.IsResolved {
			open++
		}
	}
	if open > 0 {
		problem("%d review thread(s) unresolved", open)
	}
	if n := len(unacknowledgedItems(pr, auth)); n > 0 {
		problem("%d authority comment(s) unacknowledged", n)
	}
	return report, nil
}

// latestApproval returns the newest agent approval record, original or carried.
func latestApproval(pr *pullRequest) *marker {
	auth := resolveAuthority(pr)
	var latest *marker
	for _, c := range pr.Comments {
		if m, ok := parseMarker(c.Body); ok && m.Kind == kindApproval && classify(c, pr.Viewer, auth) == originAgent {
			latest = &m
		}
	}
	return latest
}

// runUpdate records that the head is a simple update from main of an earlier
// reviewed or approved head: no logical conflicts were reapplied and tests
// pass. That judgment belongs to the caller; the tool records and honours it.
func runUpdate(ctx context.Context, args []string, stdout io.Writer) error {
	var t target
	flags := newFlags("update", &t)
	from := flags.String("from", "", "full reviewed or approved head SHA the update started from (required)")
	head := flags.String("head", "", "full updated head SHA; must be the PR head (required)")
	text := flags.String("note", "", "why the update was simple")
	file := flags.String("note-file", "", "note file (\"-\" for stdin)")
	if err := parseFlags(flags, args); err != nil {
		return err
	}
	note, err := readText("note", *text, *file)
	if err != nil {
		return err
	}
	if note = strings.TrimSpace(note); note == "" {
		return errors.New("--note is required")
	}
	if !shaPattern.MatchString(*from) || !shaPattern.MatchString(*head) {
		return errors.New("--from and --head must be full SHAs")
	}
	if *from == *head {
		return errors.New("--from and --head are the same commit")
	}
	if err := privacyLint("update note", note); err != nil {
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
	if pr.State != "OPEN" {
		return fmt.Errorf("PR #%d is %s", pr.Number, strings.ToLower(pr.State))
	}
	if *head != pr.HeadRefOid {
		return fmt.Errorf("updated head %s is not the PR head %s", short(*head), short(pr.HeadRefOid))
	}
	result := map[string]any{"pr": pr.Number, "from": *from, "head_sha": *head, "recorded": false}
	if simplyUpdated(pr, *from)[*head] {
		return writeJSON(stdout, result)
	}
	body := fmt.Sprintf("**Simple update** from `%s` to head `%s`: no logical conflicts reapplied and tests pass.\n\n%s", short(*from), short(*head), note)
	m := marker{Kind: kindUpdate, HeadSHA: *head, CarriedFrom: *from}
	if err := g.rest(ctx, "POST", fmt.Sprintf("repos/%s/issues/%d/comments", t.repo, t.pr), map[string]any{"body": withMarker(body, m)}, nil); err != nil {
		return fmt.Errorf("post update record: %w", err)
	}
	result["recorded"] = true
	return writeJSON(stdout, result)
}

// simplyUpdated returns start plus every head reached from it through agent
// simple-update records and carried approvals, in posting order.
func simplyUpdated(pr *pullRequest, start string) map[string]bool {
	auth := resolveAuthority(pr)
	reached := map[string]bool{start: true}
	for _, c := range pr.Comments {
		m, ok := parseMarker(c.Body)
		if ok && (m.Kind == kindUpdate || m.Kind == kindApproval) && reached[m.CarriedFrom] && classify(c, pr.Viewer, auth) == originAgent {
			reached[m.HeadSHA] = true
		}
	}
	return reached
}
