package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"strconv"
	"strings"
)

const threadsQuery = `query($owner:String!,$name:String!,$number:Int!,$endCursor:String){
  repository(owner:$owner,name:$name){pullRequest(number:$number){
    reviewThreads(first:50,after:$endCursor){
      pageInfo{hasNextPage endCursor}
      nodes{id isResolved isOutdated path line comments(first:100){` + commentFields + `}}
    }
  }}
}`

type thread struct {
	ID         string   `json:"id"`
	IsResolved bool     `json:"isResolved"`
	IsOutdated bool     `json:"isOutdated"`
	Path       string   `json:"path"`
	Line       *int     `json:"line"`
	Comments   comments `json:"comments"`
}

type threadsData struct {
	Repository struct {
		PullRequest *struct {
			ReviewThreads struct {
				Nodes []thread `json:"nodes"`
			} `json:"reviewThreads"`
		} `json:"pullRequest"`
	} `json:"repository"`
}

// runThreads prints a PR's review threads with their state and comments.
func runThreads(ctx context.Context, args []string) error {
	flags := flag.NewFlagSet("pr-threads", flag.ContinueOnError)
	pr := flags.Int("pr", 0, "pull request number (default: the current branch's PR)")
	unresolved := flags.Bool("unresolved", false, "hide resolved threads")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return errors.New(usage)
	}
	number := strconv.Itoa(*pr)
	if *pr == 0 {
		out, err := gh(ctx, "pr", "view", "--json", "number", "--jq", ".number")
		if err != nil {
			return fmt.Errorf("find the current branch's PR (or pass --pr): %w", err)
		}
		number = strings.TrimSpace(string(out))
	}
	pages, err := graphql[threadsData](ctx, threadsQuery, append(repoFields, "-F", "number="+number)...)
	if err != nil {
		return err
	}
	var threads []thread
	open := 0
	for _, p := range pages {
		if p.Data.Repository.PullRequest == nil {
			return fmt.Errorf("PR #%s not found", number)
		}
		threads = append(threads, p.Data.Repository.PullRequest.ReviewThreads.Nodes...)
	}
	for _, t := range threads {
		if !t.IsResolved {
			open++
		}
	}
	fmt.Printf("PR #%s: %d threads, %d unresolved\n", number, len(threads), open)
	for _, t := range threads {
		if t.IsResolved && *unresolved {
			continue
		}
		state := "open"
		if t.IsResolved {
			state = "resolved"
		}
		if t.IsOutdated {
			state += ", outdated"
		}
		location := t.Path
		if t.Line != nil {
			location += ":" + strconv.Itoa(*t.Line)
		}
		fmt.Printf("\n[%s] %s  %s\n", state, t.ID, location)
		for _, c := range t.Comments.Nodes {
			body := strings.ReplaceAll(strings.TrimSpace(c.Body), "\n", "\n    ")
			fmt.Printf("  %s  %s\n    %s\n", c.Author.Login, c.CreatedAt.UTC().Format("2006-01-02 15:04"), body)
		}
	}
	return nil
}
