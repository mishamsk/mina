package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const watchQuery = `query($owner:String!,$name:String!){
  repository(owner:$owner,name:$name){
    owner{login}
    defaultBranchRef{target{... on Commit{oid messageHeadline}}}
    pullRequests(states:OPEN,first:30,orderBy:{field:CREATED_AT,direction:ASC}){nodes{
      number title isDraft headRefOid statusCheckRollup{state}
      comments(last:30){` + commentFields + `}
      reviews(last:30){` + commentFields + `}
      reviewThreads(last:100){nodes{isResolved comments(last:20){` + commentFields + `}}}
    }}
  }
}`

// goneQuery words a PR that left the open list as "merged as <sha>" or "closed".
const goneQuery = `if .mergeCommit then "merged as " + .mergeCommit.oid[:7] else (.state | ascii_downcase) end`

// agentSignature matches the last line of every comment an agent posts.
var agentSignature = regexp.MustCompile(`(^|\n)— agent: [^\n]+$`)

type watchData struct {
	Repository struct {
		Owner            struct{ Login string } `json:"owner"`
		DefaultBranchRef struct {
			Target struct {
				Oid             string `json:"oid"`
				MessageHeadline string `json:"messageHeadline"`
			} `json:"target"`
		} `json:"defaultBranchRef"`
		PullRequests struct {
			Nodes []struct {
				Number            int                     `json:"number"`
				Title             string                  `json:"title"`
				IsDraft           bool                    `json:"isDraft"`
				HeadRefOid        string                  `json:"headRefOid"`
				StatusCheckRollup *struct{ State string } `json:"statusCheckRollup"`
				Comments          comments                `json:"comments"`
				Reviews           comments                `json:"reviews"`
				ReviewThreads     struct {
					Nodes []struct {
						IsResolved bool     `json:"isResolved"`
						Comments   comments `json:"comments"`
					} `json:"nodes"`
				} `json:"reviewThreads"`
			} `json:"nodes"`
		} `json:"pullRequests"`
	} `json:"repository"`
}

type prState struct {
	Stage         string   `json:"stage"`
	Head          string   `json:"head"`
	CI            string   `json:"ci"`
	Unresolved    int      `json:"unresolved"`
	OwnerComments []string `json:"owner_comments"`
}

// snapshot is what one run saw of main and the open PRs.
type snapshot struct {
	Main string          `json:"main"`
	PRs  map[int]prState `json:"prs"`
}

// runWatch prints what changed on main and the open PRs since the snapshot
// from the last run, then saves the new snapshot. A first run has no snapshot
// and prints the current state.
func runWatch(ctx context.Context, args []string) error {
	flags := flag.NewFlagSet("pr-watch", flag.ContinueOnError)
	statePath := flags.String("state", "build/pr-watch.json", "snapshot file carried between runs")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return errors.New(usage)
	}
	var before snapshot
	saved, err := os.ReadFile(*statePath)
	if err == nil {
		err = json.Unmarshal(saved, &before)
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("read snapshot: %w", err)
	}
	pages, err := graphql[watchData](ctx, watchQuery, repoFields...)
	if err != nil {
		return err
	}
	repo := pages[0].Data.Repository
	main := repo.DefaultBranchRef.Target
	after := snapshot{Main: main.Oid, PRs: map[int]prState{}}
	if before.Main == "" {
		fmt.Printf("main at %s: %s\n", main.Oid[:7], main.MessageHeadline)
	} else if before.Main != main.Oid {
		fmt.Printf("main moved %s → %s: %s\n", before.Main[:7], main.Oid[:7], main.MessageHeadline)
	}
	for _, pr := range repo.PullRequests.Nodes {
		now := prState{Stage: "ready", Head: pr.HeadRefOid[:7], CI: "NONE"}
		if pr.IsDraft {
			now.Stage = "draft"
		}
		if pr.StatusCheckRollup != nil {
			now.CI = pr.StatusCheckRollup.State
		}
		all := []comments{pr.Comments, pr.Reviews}
		for _, t := range pr.ReviewThreads.Nodes {
			if !t.IsResolved {
				now.Unresolved++
			}
			all = append(all, t.Comments)
		}
		was, known := before.PRs[pr.Number]
		if !known {
			fmt.Printf("#%d open: %s (%s, head %s, CI %s, %d unresolved)\n", pr.Number, pr.Title, now.Stage, now.Head, now.CI, now.Unresolved)
			was = now // no changes to print, and no owner comments reported yet
		}
		if was.Head != now.Head {
			fmt.Printf("#%d head %s → %s\n", pr.Number, was.Head, now.Head)
		}
		if was.Stage != now.Stage {
			fmt.Printf("#%d %s → %s\n", pr.Number, was.Stage, now.Stage)
		}
		if was.CI != now.CI {
			fmt.Printf("#%d CI %s → %s\n", pr.Number, was.CI, now.CI)
		}
		if was.Unresolved != now.Unresolved {
			fmt.Printf("#%d unresolved threads %d → %d\n", pr.Number, was.Unresolved, now.Unresolved)
		}
		for _, list := range all {
			for _, c := range list.Nodes {
				body := strings.TrimSpace(c.Body)
				// Agents post under the owner's account; only their comments end with the signature.
				if c.Author.Login != repo.Owner.Login || c.PublishedAt == nil || body == "" || agentSignature.MatchString(body) {
					continue
				}
				now.OwnerComments = append(now.OwnerComments, c.ID)
				if !slices.Contains(was.OwnerComments, c.ID) {
					firstLine, _, _ := strings.Cut(body, "\n")
					fmt.Printf("#%d owner comment: %s  %q\n", pr.Number, c.URL, strings.TrimSpace(firstLine))
				}
			}
		}
		after.PRs[pr.Number] = now
	}
	for _, number := range slices.Sorted(maps.Keys(before.PRs)) {
		if _, open := after.PRs[number]; open {
			continue
		}
		out, err := gh(ctx, "pr", "view", strconv.Itoa(number), "--json", "state,mergeCommit", "--jq", goneQuery)
		if err != nil {
			return err
		}
		fmt.Printf("#%d %s", number, out)
	}
	data, err := json.MarshalIndent(after, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(*statePath), 0o755); err != nil {
		return err
	}
	return os.WriteFile(*statePath, data, 0o644)
}
