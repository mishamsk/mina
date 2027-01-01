//go:build plaidrecord

package runtime_test

import (
	"testing"

	"github.com/mishamsk/mina/internal/apptest"
)

// TestPlaidRecord records from Plaid Sandbox. `just plaid-record` runs it.
func TestPlaidRecord(t *testing.T) {
	for _, recorded := range recordedPlaidScenarios {
		t.Run(recorded.name, func(t *testing.T) { apptest.RecordPlaid(t, recorded.name) })
	}
}

// TestPlaidLive is what the process that talks to Plaid Sandbox runs.
func TestPlaidLive(t *testing.T) {
	for _, recorded := range recordedPlaidScenarios {
		t.Run(recorded.name, func(t *testing.T) { recorded.run(t, apptest.LivePlaid(t, recorded.name, recorded.setup)) })
	}
}
