package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// repoFields lets gh fill in the checkout's repository for $owner and $name.
var repoFields = []string{"-F", "owner={owner}", "-F", "name={repo}"}

// gh runs the gh CLI, which owns authentication and repository selection.
func gh(ctx context.Context, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "gh", args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("gh %s: %w: %s", args[0], err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}

// prNumber returns the given PR number, or the current branch's PR for zero.
func prNumber(ctx context.Context, pr int) (string, error) {
	if pr != 0 {
		return strconv.Itoa(pr), nil
	}
	out, err := gh(ctx, "pr", "view", "--json", "number", "--jq", ".number")
	if err != nil {
		return "", fmt.Errorf("find the current branch's PR (or pass --pr): %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

type page[T any] struct {
	Data T `json:"data"`
}

// graphql runs one GraphQL document and returns every page; gh follows a
// query's $endCursor itself and exits non-zero on GraphQL errors.
func graphql[T any](ctx context.Context, document string, fields ...string) ([]page[T], error) {
	args := append([]string{"api", "graphql", "--paginate", "--slurp", "-f", "query=" + document}, fields...)
	out, err := gh(ctx, args...)
	if err != nil {
		return nil, err
	}
	var pages []page[T]
	return pages, json.Unmarshal(out, &pages)
}

const commentFields = `nodes{id author{login} body url createdAt publishedAt}`

// comments is one connection of issue comments, reviews or thread comments.
type comments struct {
	Nodes []struct {
		ID          string                 `json:"id"`
		Author      struct{ Login string } `json:"author"`
		Body        string                 `json:"body"`
		URL         string                 `json:"url"`
		CreatedAt   time.Time              `json:"createdAt"`
		PublishedAt *time.Time             `json:"publishedAt"`
	} `json:"nodes"`
}
