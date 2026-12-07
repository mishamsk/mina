package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"time"
)

type prSnapshot struct {
	State          string   `json:"state"`
	Head           string   `json:"head"`
	Draft          bool     `json:"draft"`
	CI             string   `json:"ci"`
	Mergeable      string   `json:"mergeable"`
	Unresolved     int      `json:"unresolved_threads"`
	Unacknowledged []string `json:"unacknowledged"`
}

type watchSnapshot struct {
	Repo    string                `json:"repo"`
	MainRef string                `json:"main_ref"`
	MainSHA string                `json:"main_sha"`
	PRs     map[string]prSnapshot `json:"prs"`
}

type watchEvent struct {
	Type        string           `json:"type"`
	PR          int              `json:"pr,omitempty"`
	From        string           `json:"from,omitempty"`
	To          string           `json:"to,omitempty"`
	External    *bool            `json:"external,omitempty"`
	By          string           `json:"by,omitempty"`
	MergeCommit string           `json:"merge_commit,omitempty"`
	Items       []unacknowledged `json:"items,omitempty"`
	Error       string           `json:"error,omitempty"`
}

// runWatch compares main and every factory PR (open, same-repository) with
// the previous run's snapshot and prints events only when something changed.
func runWatch(ctx context.Context, args []string, stdout io.Writer) error {
	var t target
	flags := newFlags("watch", &t)
	statePath := flags.String("state", "", "snapshot file carried between runs (created on first run)")
	if err := parseFlags(flags, args); err != nil {
		return err
	}
	if t.pr != 0 {
		return errors.New("watch covers every factory PR; --pr is not supported")
	}
	if *statePath == "" {
		return errors.New("--state is required")
	}
	g := github{}
	if err := t.resolve(ctx, g, false); err != nil {
		return err
	}
	previous, err := readSnapshot(*statePath)
	if err != nil {
		return err
	}
	if previous != nil && previous.Repo != t.repo {
		return fmt.Errorf("snapshot %s belongs to %s, not %s", *statePath, previous.Repo, t.repo)
	}

	var repo struct {
		Repository struct {
			DefaultBranchRef struct {
				Name   string `json:"name"`
				Target struct {
					Oid string `json:"oid"`
				} `json:"target"`
			} `json:"defaultBranchRef"`
			PullRequests struct {
				PageInfo struct {
					HasNextPage bool `json:"hasNextPage"`
				} `json:"pageInfo"`
				Nodes []struct {
					Number            int  `json:"number"`
					IsCrossRepository bool `json:"isCrossRepository"`
				} `json:"nodes"`
			} `json:"pullRequests"`
		} `json:"repository"`
	}
	if err := g.graphql(ctx, `query($owner:String!,$name:String!){repository(owner:$owner,name:$name){
  defaultBranchRef{name target{oid}}
  pullRequests(states:OPEN,first:100){pageInfo{hasNextPage} nodes{number isCrossRepository}}
}}`, map[string]any{"owner": t.owner(), "name": t.name()}, &repo); err != nil {
		return err
	}
	if repo.Repository.PullRequests.PageInfo.HasNextPage {
		return errors.New("more than 100 open PRs; watch cannot see them all")
	}
	current := &watchSnapshot{
		Repo:    t.repo,
		MainRef: repo.Repository.DefaultBranchRef.Name,
		MainSHA: repo.Repository.DefaultBranchRef.Target.Oid,
		PRs:     map[string]prSnapshot{},
	}
	numbers := map[int]bool{}
	for _, node := range repo.Repository.PullRequests.Nodes {
		if !node.IsCrossRepository {
			numbers[node.Number] = true
		}
	}
	if previous != nil {
		for key := range previous.PRs {
			if n, err := strconv.Atoi(key); err == nil {
				numbers[n] = true
			}
		}
	}
	sorted := make([]int, 0, len(numbers))
	for n := range numbers {
		sorted = append(sorted, n)
	}
	sort.Ints(sorted)

	events := []watchEvent{}
	if previous != nil && previous.MainSHA != current.MainSHA {
		events = append(events, watchEvent{Type: "main_moved", From: previous.MainSHA, To: current.MainSHA})
	}
	for _, n := range sorted {
		pr, err := g.fetchPR(ctx, target{repo: t.repo, pr: n})
		if err != nil {
			// Keep watching the rest; carry this PR's last snapshot forward.
			if ctx.Err() != nil {
				return err
			}
			events = append(events, watchEvent{Type: "pr_error", PR: n, Error: err.Error()})
			if previous != nil {
				if before, ok := previous.PRs[strconv.Itoa(n)]; ok {
					current.PRs[strconv.Itoa(n)] = before
				}
			}
			continue
		}
		auth := resolveAuthority(pr)
		unacked := unacknowledgedItems(pr, auth)
		snap := prSnapshot{State: pr.State, Head: pr.HeadRefOid, Draft: pr.IsDraft, CI: pr.ci(), Mergeable: pr.Mergeable, Unacknowledged: []string{}}
		for _, thread := range pr.Threads {
			if !thread.IsResolved {
				snap.Unresolved++
			}
		}
		for _, item := range unacked {
			snap.Unacknowledged = append(snap.Unacknowledged, item.ID+"@"+item.Version.Format(time.RFC3339Nano))
		}
		if snap.Mergeable == "UNKNOWN" && previous != nil {
			// GitHub recomputes mergeability after pushes; keep the last known value.
			if before, ok := previous.PRs[strconv.Itoa(n)]; ok {
				snap.Mergeable = before.Mergeable
			}
		}
		key := strconv.Itoa(n)
		if pr.State == "OPEN" {
			current.PRs[key] = snap
		}
		if previous == nil {
			continue
		}
		before, known := previous.PRs[key]
		if !known {
			events = append(events, watchEvent{Type: "pr_opened", PR: n, To: pr.HeadRefOid})
			before = prSnapshot{State: "OPEN", Head: pr.HeadRefOid, Draft: pr.IsDraft, CI: snap.CI, Mergeable: snap.Mergeable, Unresolved: snap.Unresolved}
		}
		events = append(events, prEvents(pr, before, snap, unacked)...)
	}
	// Report before saving, so events that fail to print are reported again.
	if len(events) > 0 {
		if err := writeJSON(stdout, map[string]any{"repo": t.repo, "checked_at": time.Now().UTC().Format(time.RFC3339), "events": events}); err != nil {
			return err
		}
	}
	return writeSnapshot(*statePath, current)
}

func prEvents(pr *pullRequest, before, after prSnapshot, unacked []unacknowledged) []watchEvent {
	events := []watchEvent{}
	n := pr.Number
	switch {
	case pr.State == "MERGED" && before.State != "MERGED":
		external := !factoryMerged(pr)
		events = append(events, watchEvent{Type: "pr_merged", PR: n, External: &external, By: pr.MergedBy, MergeCommit: pr.MergeCommit})
		return events
	case pr.State == "CLOSED" && before.State != "CLOSED":
		return append(events, watchEvent{Type: "pr_closed", PR: n})
	}
	if before.Head != after.Head {
		committer := pr.Head.Committer
		webFlow := committer.Email == "noreply@github.com" || (committer.User != nil && committer.User.Login == "web-flow")
		external := pr.Head.Oid == pr.HeadRefOid && webFlow
		events = append(events, watchEvent{Type: "head_moved", PR: n, From: before.Head, To: after.Head, External: &external, By: pr.Head.Committer.Name})
	}
	if before.Draft != after.Draft {
		events = append(events, watchEvent{Type: "draft_changed", PR: n, From: strconv.FormatBool(before.Draft), To: strconv.FormatBool(after.Draft)})
	}
	if before.CI != after.CI {
		events = append(events, watchEvent{Type: "ci_changed", PR: n, From: before.CI, To: after.CI})
	}
	if before.Mergeable != after.Mergeable {
		events = append(events, watchEvent{Type: "mergeable_changed", PR: n, From: before.Mergeable, To: after.Mergeable})
	}
	if before.Unresolved != after.Unresolved {
		events = append(events, watchEvent{Type: "threads_changed", PR: n, From: strconv.Itoa(before.Unresolved), To: strconv.Itoa(after.Unresolved)})
	}
	seen := map[string]bool{}
	for _, id := range before.Unacknowledged {
		seen[id] = true
	}
	var fresh []unacknowledged
	for i, item := range unacked {
		if !seen[after.Unacknowledged[i]] {
			fresh = append(fresh, item)
		}
	}
	if len(fresh) > 0 {
		events = append(events, watchEvent{Type: "authority_comment", PR: n, Items: fresh})
	}
	return events
}

// factoryMerged reports whether the gh viewer merged the PR after the merge
// command recorded its intent for that head. Agents share the authority's
// account, so a click by the authority on the same head is indistinguishable.
func factoryMerged(pr *pullRequest) bool {
	if pr.MergedBy != pr.Viewer {
		return false
	}
	auth := resolveAuthority(pr)
	for _, c := range pr.Comments {
		if m, ok := parseMarker(c.Body); ok && m.Kind == kindMerge && m.HeadSHA == pr.HeadRefOid && classify(c, pr.Viewer, auth) == originAgent {
			return true
		}
	}
	return false
}

func readSnapshot(path string) (*watchSnapshot, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var snap watchSnapshot
	if err := json.Unmarshal(data, &snap); err != nil {
		return nil, fmt.Errorf("read snapshot %s: %w", path, err)
	}
	if snap.PRs == nil {
		snap.PRs = map[string]prSnapshot{}
	}
	return &snap, nil
}

func writeSnapshot(path string, snap *watchSnapshot) error {
	data, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".prreview-watch-*")
	if err != nil {
		return err
	}
	if _, err := tmp.Write(append(data, '\n')); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmp.Name())
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmp.Name())
		return err
	}
	return os.Rename(tmp.Name(), path)
}
