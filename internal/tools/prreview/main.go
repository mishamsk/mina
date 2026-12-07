// prreview is the factory's mechanical GitHub PR review interface: it reads a
// filtered PR digest, posts marked rounds and replies, manages UI evidence,
// guards squash merges on recorded approvals, and detects PR changes.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"
)

const usage = `usage: just pr-review <command> [flags]

commands:
  state     filtered PR digest, human authority, diff fingerprint; --reconcile adds the ready check
  post      post one review round from a JSON file (idempotent per round)
  reply     reply on a thread (--resolve/--reopen), acknowledge a comment (--ack), or post a PR note
  evidence  attach | verify the UI evidence block in the PR description
  update    record a simple update from main that keeps the review and approval
  approve   record a chat or bb approval with the head SHA and diff fingerprint
  merge     guarded squash merge on a recorded approval
  watch     report PR and main changes since the last run

Common flags: --repo owner/name (default: current checkout), --pr N (default: current branch's PR).`

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "pr-review:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, stdout io.Writer) error {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" || args[0] == "help" {
		_, err := fmt.Fprintln(stdout, usage)
		return err
	}
	commands := map[string]func(context.Context, []string, io.Writer) error{
		"state":    runState,
		"post":     runPost,
		"reply":    runReply,
		"evidence": runEvidence,
		"update":   runUpdate,
		"approve":  runApprove,
		"merge":    runMerge,
		"watch":    runWatch,
	}
	command, ok := commands[args[0]]
	if !ok {
		return fmt.Errorf("unknown command %q\n%s", args[0], usage)
	}
	err := command(ctx, args[1:], stdout)
	if errors.Is(err, flag.ErrHelp) {
		return nil
	}
	return err
}

// target holds the common repository and PR selection flags.
type target struct {
	repo string
	pr   int
}

func newFlags(name string, t *target) *flag.FlagSet {
	flags := flag.NewFlagSet("pr-review "+name, flag.ContinueOnError)
	flags.StringVar(&t.repo, "repo", "", "repository as owner/name (default: the current checkout's GitHub repository)")
	flags.IntVar(&t.pr, "pr", 0, "pull request number (default: the current branch's PR)")
	return flags
}

func parseFlags(flags *flag.FlagSet, args []string) error {
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("unexpected arguments: %s", strings.Join(flags.Args(), " "))
	}
	return nil
}

// resolve fills in the repository and PR number from the current checkout when
// they were not given.
func (t *target) resolve(ctx context.Context, gh github, needPR bool) error {
	if needPR && t.pr == 0 {
		// gh selects the current branch's PR only without --repo.
		if t.repo != "" {
			return errors.New("--pr is required with --repo")
		}
		var pr struct {
			Number int `json:"number"`
		}
		if err := gh.cliJSON(ctx, &pr, "pr", "view", "--json", "number"); err != nil {
			return fmt.Errorf("resolve the current branch's PR (pass --pr): %w", err)
		}
		t.pr = pr.Number
	}
	if t.repo == "" {
		var repo struct {
			NameWithOwner string `json:"nameWithOwner"`
		}
		if err := gh.cliJSON(ctx, &repo, "repo", "view", "--json", "nameWithOwner"); err != nil {
			return fmt.Errorf("resolve repository: %w", err)
		}
		t.repo = repo.NameWithOwner
	}
	if _, _, ok := strings.Cut(t.repo, "/"); !ok {
		return fmt.Errorf("--repo must be owner/name, got %q", t.repo)
	}
	return nil
}

func (t target) owner() string {
	owner, _, _ := strings.Cut(t.repo, "/")
	return owner
}

func (t target) name() string {
	_, name, _ := strings.Cut(t.repo, "/")
	return name
}

func writeJSON(w io.Writer, value any) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(value)
}

// readText returns the flag text or the named file's content ("-" is stdin).
func readText(flag, text, file string) (string, error) {
	if text != "" && file != "" {
		return "", fmt.Errorf("pass either --%s or --%s-file, not both", flag, flag)
	}
	if file == "" {
		return text, nil
	}
	var data []byte
	var err error
	if file == "-" {
		data, err = io.ReadAll(os.Stdin)
	} else {
		data, err = os.ReadFile(file)
	}
	if err != nil {
		return "", err
	}
	return string(data), nil
}
