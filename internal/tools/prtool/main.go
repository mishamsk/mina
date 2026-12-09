// prtool gives agents the pull-request operations the gh CLI lacks: listing
// review threads, replying in one, keeping one review summary comment, and
// reporting what changed since the last run.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
)

const usage = `usage:
  just pr-threads [--pr N] [--unresolved]
  just pr-reply --thread ID (--body TEXT | --body-file PATH) [--resolve | --reopen]
  just pr-summary [--pr N] --verdict TEXT --round TEXT (--body TEXT | --body-file PATH) [--refuted-file PATH]
  just pr-watch [--state PATH]`

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "prtool:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	commands := map[string]func(context.Context, []string) error{
		"threads": runThreads,
		"reply":   runReply,
		"summary": runSummary,
		"watch":   runWatch,
	}
	if len(args) == 0 || commands[args[0]] == nil {
		return errors.New(usage)
	}
	err := commands[args[0]](ctx, args[1:])
	if errors.Is(err, flag.ErrHelp) {
		return nil
	}
	return err
}

// readBody returns the body text from the flag or the file; "-" reads stdin.
func readBody(text, file string) (string, error) {
	switch file {
	case "":
		return text, nil
	case "-":
		data, err := io.ReadAll(os.Stdin)
		return string(data), err
	}
	data, err := os.ReadFile(file)
	return string(data), err
}
