package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"strings"
)

// runReply posts one reply in a review thread, reopening the thread before it
// or resolving the thread after it when asked.
func runReply(ctx context.Context, args []string) error {
	flags := flag.NewFlagSet("pr-reply", flag.ContinueOnError)
	threadID := flags.String("thread", "", "review thread ID, as printed by pr-threads")
	text := flags.String("body", "", "reply text")
	file := flags.String("body-file", "", `file holding the reply text ("-" for stdin)`)
	resolve := flags.Bool("resolve", false, "resolve the thread after replying")
	reopen := flags.Bool("reopen", false, "reopen the thread before replying")
	if err := flags.Parse(args); err != nil {
		return err
	}
	body, err := readBody(*text, *file)
	if err != nil {
		return err
	}
	if flags.NArg() != 0 || *threadID == "" || strings.TrimSpace(body) == "" || (*resolve && *reopen) {
		return errors.New(usage)
	}
	// GitHub runs the fields of one mutation in order.
	document, state := "mutation($thread:ID!,$body:String!){", ""
	if *reopen {
		document += "unresolveReviewThread(input:{threadId:$thread}){thread{id}}"
		state = "; thread reopened"
	}
	document += "addPullRequestReviewThreadReply(input:{pullRequestReviewThreadId:$thread,body:$body}){comment{url}}"
	if *resolve {
		document += "resolveReviewThread(input:{threadId:$thread}){thread{id}}"
		state = "; thread resolved"
	}
	type result struct {
		Reply struct {
			Comment struct {
				URL string `json:"url"`
			} `json:"comment"`
		} `json:"addPullRequestReviewThreadReply"`
	}
	pages, err := graphql[result](ctx, document+"}", "-f", "thread="+*threadID, "-f", "body="+strings.TrimSpace(body))
	if err != nil {
		return err
	}
	fmt.Printf("replied %s%s\n", pages[0].Data.Reply.Comment.URL, state)
	return nil
}
