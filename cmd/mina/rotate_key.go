package main

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"

	"github.com/mishamsk/mina/internal/runtime"
)

func newDBRotateKeyCommand(stdout, stderr io.Writer) *cobra.Command {
	var newKeyEnv string
	cmd := &cobra.Command{
		Use:   "rotate-key PATH [PATH...]",
		Short: "Rotate the encryption key of offline Mina databases in place",
		Long: `Stop Mina first. Supply database files or directories (direct files only).
The current key comes from MINA_DATABASE_ENCRYPTION_KEY. By default a single
new key is written to stdout before replacement. Save it securely even if
the run fails. Use --new-key-env to supply a key or resume an interrupted run.
Each replacement preserves all schemas without migrating. Plaintext files,
non-Mina files and databases already using the supplied key are skipped.`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, paths []string) error {
			if cmd.Flags().Changed("new-key-env") && newKeyEnv == "" {
				return errors.New("--new-key-env requires an environment variable name")
			}
			report := func(path, status string) {
				_, _ = fmt.Fprintf(stderr, "%q: %s\n", path, status)
			}
			publish := func(key string) error { return writeRotationKey(stdout, key) }
			if err := runtime.RotateDatabaseKeys(cmd.Context(), paths, newKeyEnv, publish, report); err != nil {
				return commandExitError(err)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&newKeyEnv, "new-key-env", "", "read the replacement key from this environment variable instead of generating one")
	return cmd
}

func writeRotationKey(stdout io.Writer, key string) error {
	file, ok := stdout.(*os.File)
	if !ok {
		_, err := fmt.Fprintln(stdout, key)
		return err
	}
	info, err := file.Stat()
	if err != nil {
		return err
	}
	if null, err := os.Stat(os.DevNull); err == nil && os.SameFile(info, null) {
		return errors.New("stdout is discarded")
	}
	if _, err := fmt.Fprintln(file, key); err != nil {
		return err
	}
	if info.Mode().IsRegular() {
		return file.Sync()
	}
	return nil
}
