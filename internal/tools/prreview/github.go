package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// github runs every GitHub call through the gh CLI, so authentication and host
// selection stay with gh.
type github struct{}

func (github) exec(ctx context.Context, stdin []byte, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "gh", args...)
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		detail := strings.TrimSpace(stderr.String())
		if detail == "" {
			detail = strings.TrimSpace(stdout.String())
		}
		return nil, fmt.Errorf("gh %s: %w: %s", strings.Join(redactArgs(args), " "), err, detail)
	}
	return stdout.Bytes(), nil
}

// redactArgs keeps error messages short by dropping inline request bodies.
func redactArgs(args []string) []string {
	out := make([]string, 0, len(args))
	for _, arg := range args {
		if len(arg) > 120 {
			arg = arg[:120] + "…"
		}
		out = append(out, arg)
	}
	return out
}

func (g github) cliJSON(ctx context.Context, out any, args ...string) error {
	data, err := g.exec(ctx, nil, args...)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, out)
}

// rest calls a REST endpoint with an optional JSON body and decodes the reply.
func (g github) rest(ctx context.Context, method, path string, body, out any) error {
	args := []string{"api", "--method", method, path}
	var stdin []byte
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return err
		}
		stdin = data
		args = append(args, "--input", "-")
	}
	data, err := g.exec(ctx, stdin, args...)
	if err != nil {
		return err
	}
	if out == nil || len(bytes.TrimSpace(data)) == 0 {
		return nil
	}
	return json.Unmarshal(data, out)
}

// raw fetches a REST endpoint with a custom media type and returns the body.
func (g github) raw(ctx context.Context, path, accept string) ([]byte, error) {
	return g.exec(ctx, nil, "api", path, "-H", "Accept: "+accept)
}

func (g github) graphql(ctx context.Context, query string, variables map[string]any, out any) error {
	body, err := json.Marshal(map[string]any{"query": query, "variables": variables})
	if err != nil {
		return err
	}
	data, err := g.exec(ctx, body, "api", "graphql", "--input", "-")
	if err != nil {
		return err
	}
	var envelope struct {
		Data   json.RawMessage `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(data, &envelope); err != nil {
		return err
	}
	if len(envelope.Errors) > 0 {
		messages := make([]string, 0, len(envelope.Errors))
		for _, e := range envelope.Errors {
			messages = append(messages, e.Message)
		}
		return errors.New("graphql: " + strings.Join(messages, "; "))
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(envelope.Data, out)
}

type actor struct {
	Login string `json:"login"`
}

type comment struct {
	ID           string     `json:"id"`
	DatabaseID   int64      `json:"databaseId"`
	Author       *actor     `json:"author"`
	Body         string     `json:"body"`
	CreatedAt    time.Time  `json:"createdAt"`
	PublishedAt  *time.Time `json:"publishedAt"`
	LastEditedAt *time.Time `json:"lastEditedAt"`
	URL          string     `json:"url"`
}

// version is when the comment's latest content became visible: its edit, or
// its publication for comments drafted in a pending review.
func (c comment) version() time.Time {
	latest := c.CreatedAt
	for _, t := range []*time.Time{c.PublishedAt, c.LastEditedAt} {
		if t != nil && t.After(latest) {
			latest = *t
		}
	}
	return latest
}

func (c comment) login() string {
	if c.Author == nil {
		return ""
	}
	return c.Author.Login
}

type reviewThread struct {
	ID         string `json:"id"`
	IsResolved bool   `json:"isResolved"`
	IsOutdated bool   `json:"isOutdated"`
	Path       string `json:"path"`
	Line       *int   `json:"line"`
	Comments   struct {
		TotalCount int       `json:"totalCount"`
		Nodes      []comment `json:"nodes"`
	} `json:"comments"`
}

type review struct {
	comment
	State  string `json:"state"`
	Commit *struct {
		Oid string `json:"oid"`
	} `json:"commit"`
}

type headCommit struct {
	Oid       string `json:"oid"`
	Committer struct {
		Name  string `json:"name"`
		Email string `json:"email"`
		User  *actor `json:"user"`
	} `json:"committer"`
	StatusCheckRollup *struct {
		State string `json:"state"`
	} `json:"statusCheckRollup"`
}

// pullRequest is one read of a PR with every connection fully paginated.
type pullRequest struct {
	Repo              target
	Viewer            string
	OwnerLogin        string
	OwnerType         string
	DefaultBranch     string
	Number            int
	State             string
	IsDraft           bool
	Title             string
	Body              string
	URL               string
	HeadRefName       string
	HeadRefOid        string
	BaseRefName       string
	BaseRefOid        string
	IsCrossRepository bool
	Mergeable         string
	MergeStateStatus  string
	MergedAt          *time.Time
	MergedBy          string
	MergeCommit       string
	Labels            []string
	Head              headCommit
	Threads           []reviewThread
	Reviews           []review
	Comments          []comment
}

// ci is the head commit's check rollup; it is UNKNOWN when neither the head
// ref nor the last listed commit is the head.
func (p *pullRequest) ci() string {
	if p.Head.Oid != p.HeadRefOid {
		return "UNKNOWN"
	}
	if p.Head.StatusCheckRollup == nil {
		return "NONE"
	}
	return p.Head.StatusCheckRollup.State
}

func (p *pullRequest) hasLabel(name string) bool {
	for _, label := range p.Labels {
		if label == name {
			return true
		}
	}
	return false
}

const prHeaderQuery = `query($owner:String!,$name:String!,$number:Int!){
  viewer{login}
  repository(owner:$owner,name:$name){
    owner{__typename login}
    defaultBranchRef{name}
    pullRequest(number:$number){
      number state isDraft title body url headRefName headRefOid baseRefName baseRefOid
      isCrossRepository mergeable mergeStateStatus mergedAt mergedBy{login} mergeCommit{oid}
      labels(first:100){totalCount nodes{name}}
      headRef{target{... on Commit{oid committer{name email user{login}} statusCheckRollup{state}}}}
      commits(last:1){nodes{commit{oid committer{name email user{login}} statusCheckRollup{state}}}}
    }
  }
}`

const commentFields = `id databaseId author{login} body createdAt publishedAt lastEditedAt url`

// fetchPR reads the PR header, then pages through threads, reviews and
// timeline comments. Thread comments are read up to the first 100 per thread.
func (g github) fetchPR(ctx context.Context, t target) (*pullRequest, error) {
	var header struct {
		Viewer     actor `json:"viewer"`
		Repository *struct {
			Owner struct {
				Typename string `json:"__typename"`
				Login    string `json:"login"`
			} `json:"owner"`
			DefaultBranchRef *struct {
				Name string `json:"name"`
			} `json:"defaultBranchRef"`
			PullRequest *struct {
				Number            int        `json:"number"`
				State             string     `json:"state"`
				IsDraft           bool       `json:"isDraft"`
				Title             string     `json:"title"`
				Body              string     `json:"body"`
				URL               string     `json:"url"`
				HeadRefName       string     `json:"headRefName"`
				HeadRefOid        string     `json:"headRefOid"`
				BaseRefName       string     `json:"baseRefName"`
				BaseRefOid        string     `json:"baseRefOid"`
				IsCrossRepository bool       `json:"isCrossRepository"`
				Mergeable         string     `json:"mergeable"`
				MergeStateStatus  string     `json:"mergeStateStatus"`
				MergedAt          *time.Time `json:"mergedAt"`
				MergedBy          *actor     `json:"mergedBy"`
				MergeCommit       *struct {
					Oid string `json:"oid"`
				} `json:"mergeCommit"`
				Labels struct {
					TotalCount int `json:"totalCount"`
					Nodes      []struct {
						Name string `json:"name"`
					} `json:"nodes"`
				} `json:"labels"`
				HeadRef *struct {
					Target headCommit `json:"target"`
				} `json:"headRef"`
				Commits struct {
					Nodes []struct {
						Commit headCommit `json:"commit"`
					} `json:"nodes"`
				} `json:"commits"`
			} `json:"pullRequest"`
		} `json:"repository"`
	}
	vars := map[string]any{"owner": t.owner(), "name": t.name(), "number": t.pr}
	if err := g.graphql(ctx, prHeaderQuery, vars, &header); err != nil {
		return nil, err
	}
	if header.Repository == nil || header.Repository.PullRequest == nil {
		return nil, fmt.Errorf("PR %s#%d not found", t.repo, t.pr)
	}
	h := header.Repository.PullRequest
	pr := &pullRequest{
		Repo:              t,
		Viewer:            header.Viewer.Login,
		OwnerLogin:        header.Repository.Owner.Login,
		OwnerType:         header.Repository.Owner.Typename,
		Number:            h.Number,
		State:             h.State,
		IsDraft:           h.IsDraft,
		Title:             h.Title,
		Body:              h.Body,
		URL:               h.URL,
		HeadRefName:       h.HeadRefName,
		HeadRefOid:        h.HeadRefOid,
		BaseRefName:       h.BaseRefName,
		BaseRefOid:        h.BaseRefOid,
		IsCrossRepository: h.IsCrossRepository,
		Mergeable:         h.Mergeable,
		MergeStateStatus:  h.MergeStateStatus,
		MergedAt:          h.MergedAt,
	}
	if header.Repository.DefaultBranchRef != nil {
		pr.DefaultBranch = header.Repository.DefaultBranchRef.Name
	}
	if h.MergedBy != nil {
		pr.MergedBy = h.MergedBy.Login
	}
	if h.MergeCommit != nil {
		pr.MergeCommit = h.MergeCommit.Oid
	}
	if h.Labels.TotalCount > len(h.Labels.Nodes) {
		return nil, fmt.Errorf("PR #%d has %d labels; more than 100 is unsupported", h.Number, h.Labels.TotalCount)
	}
	for _, label := range h.Labels.Nodes {
		pr.Labels = append(pr.Labels, label.Name)
	}
	// Prefer the head ref's commit; the last listed PR commit is a fallback for
	// deleted branches and need not be the head after a rebase.
	switch {
	case h.HeadRef != nil && h.HeadRef.Target.Oid == h.HeadRefOid:
		pr.Head = h.HeadRef.Target
	case len(h.Commits.Nodes) > 0:
		pr.Head = h.Commits.Nodes[0].Commit
	}
	var err error
	if pr.Threads, err = connection[reviewThread](ctx, g, t, "reviewThreads",
		"id isResolved isOutdated path line comments(first:100){totalCount nodes{"+commentFields+"}}"); err != nil {
		return nil, err
	}
	for _, thread := range pr.Threads {
		if thread.Comments.TotalCount > len(thread.Comments.Nodes) {
			return nil, fmt.Errorf("thread %s has %d comments; more than 100 per thread is unsupported", thread.ID, thread.Comments.TotalCount)
		}
	}
	if pr.Reviews, err = connection[review](ctx, g, t, "reviews", commentFields+" state commit{oid}"); err != nil {
		return nil, err
	}
	if pr.Comments, err = connection[comment](ctx, g, t, "comments", commentFields); err != nil {
		return nil, err
	}
	return pr, nil
}

// connection pages through one PR connection.
func connection[T any](ctx context.Context, g github, t target, field, nodeFields string) ([]T, error) {
	query := fmt.Sprintf(`query($owner:String!,$name:String!,$number:Int!,$after:String){
  repository(owner:$owner,name:$name){pullRequest(number:$number){
    %s(first:100,after:$after){pageInfo{hasNextPage endCursor} nodes{%s}}
  }}
}`, field, nodeFields)
	var all []T
	var after any
	for {
		var page struct {
			Repository struct {
				PullRequest map[string]struct {
					PageInfo struct {
						HasNextPage bool   `json:"hasNextPage"`
						EndCursor   string `json:"endCursor"`
					} `json:"pageInfo"`
					Nodes []T `json:"nodes"`
				} `json:"pullRequest"`
			} `json:"repository"`
		}
		vars := map[string]any{"owner": t.owner(), "name": t.name(), "number": t.pr, "after": after}
		if err := g.graphql(ctx, query, vars, &page); err != nil {
			return nil, fmt.Errorf("read %s: %w", field, err)
		}
		conn := page.Repository.PullRequest[field]
		all = append(all, conn.Nodes...)
		if !conn.PageInfo.HasNextPage {
			return all, nil
		}
		after = conn.PageInfo.EndCursor
	}
}

// gitOutput runs a read-only git command in the current checkout.
func gitOutput(ctx context.Context, args ...string) (string, error) {
	out, err := exec.CommandContext(ctx, "git", args...).Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
	}
	return strings.TrimSpace(string(out)), nil
}
