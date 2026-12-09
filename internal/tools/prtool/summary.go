package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"regexp"
	"strings"
)

const (
	summaryHeading   = "## Review summary\n\n"
	summarySignature = "— agent: review-round"
	refutedOpening   = "<details>\n<summary>Refuted claims</summary>\n\n"
)

// summaryPattern captures the round blocks and the refuted list of a comment
// this command wrote.
var summaryPattern = regexp.MustCompile(`(?s)^## Review summary\n\n\*\*[^\n]*\*\*\n\n(.*?)(?:<details>\n<summary>Refuted claims</summary>\n\n(.*?)\n\n</details>\n\n)?— agent: review-round$`)

// runSummary appends one review round to the PR's review summary comment,
// creating the comment for the first round.
func runSummary(ctx context.Context, args []string) error {
	flags := flag.NewFlagSet("pr-summary", flag.ContinueOnError)
	pr := flags.Int("pr", 0, "pull request number (default: the current branch's PR)")
	verdict := flags.String("verdict", "", "verdict after this round, such as CLEAN")
	round := flags.String("round", "", "label of this round, such as its provider and reviewed SHA")
	text := flags.String("body", "", "this round's stats, as Markdown")
	file := flags.String("body-file", "", `file holding this round's stats ("-" for stdin)`)
	refutedFile := flags.String("refuted-file", "", "file with one newly refuted claim and its reason per line")
	if err := flags.Parse(args); err != nil {
		return err
	}
	body, err := readBody(*text, *file)
	if err != nil {
		return err
	}
	body = strings.TrimSpace(body)
	if flags.NArg() != 0 || body == "" || !oneLine(*verdict) || !oneLine(*round) {
		return errors.New(usage)
	}
	var claims []string
	if *refutedFile != "" {
		data, err := os.ReadFile(*refutedFile)
		if err != nil {
			return err
		}
		for line := range strings.SplitSeq(string(data), "\n") {
			if line = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "- ")); line != "" {
				claims = append(claims, "- "+line)
			}
		}
	}
	number, err := prNumber(ctx, *pr)
	if err != nil {
		return err
	}

	// Agents share the repository owner's login, so the comment is found by
	// its first and last lines.
	out, err := gh(ctx, "api", "--paginate", "repos/{owner}/{repo}/issues/"+number+"/comments?per_page=100",
		"--jq", `.[] | select(.body | startswith("## Review summary")) | {id, body, html_url}`)
	if err != nil {
		return err
	}
	type comment struct {
		ID   int64  `json:"id"`
		Body string `json:"body"`
		URL  string `json:"html_url"`
	}
	var existing *comment
	for decoder := json.NewDecoder(strings.NewReader(string(out))); existing == nil && decoder.More(); {
		var c comment
		if err := decoder.Decode(&c); err != nil {
			return err
		}
		c.Body = strings.TrimSpace(strings.ReplaceAll(c.Body, "\r\n", "\n"))
		if strings.HasSuffix(c.Body, "\n"+summarySignature) {
			existing = &c
		}
	}

	rounds, refuted, count := "", "", 1
	if existing != nil {
		match := summaryPattern.FindStringSubmatch(existing.Body)
		if match == nil {
			return fmt.Errorf("%s is not in the format pr-summary writes", existing.URL)
		}
		rounds, refuted = match[1], match[2]
		count = strings.Count(rounds, "<summary>Round ") + 1
	}
	rounds += fmt.Sprintf("<details>\n<summary>Round %d · %s</summary>\n\n%s\n\n</details>\n\n", count, strings.TrimSpace(*round), body)
	if refuted != "" {
		claims = append(strings.Split(refuted, "\n"), claims...)
	}
	refuted = strings.Join(claims, "\n")
	plural := "s"
	if count == 1 {
		plural = ""
	}
	updated := summaryHeading + fmt.Sprintf("**%s · %d round%s**\n\n", strings.TrimSpace(*verdict), count, plural) + rounds
	if refuted != "" {
		updated += refutedOpening + refuted + "\n\n</details>\n\n"
	}
	updated += summarySignature

	endpoint := []string{"api", "repos/{owner}/{repo}/issues/" + number + "/comments"}
	if existing != nil {
		endpoint = []string{"api", "-X", "PATCH", fmt.Sprintf("repos/{owner}/{repo}/issues/comments/%d", existing.ID)}
	}
	url, err := gh(ctx, append(endpoint, "-f", "body="+updated, "--jq", ".html_url")...)
	if err != nil {
		return err
	}
	fmt.Printf("round %d appended to %s\n", count, strings.TrimSpace(string(url)))
	return nil
}

// oneLine reports whether text is a non-empty single line.
func oneLine(text string) bool {
	return strings.TrimSpace(text) != "" && !strings.Contains(text, "\n")
}
