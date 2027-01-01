package runtime_test

import (
	"testing"

	"github.com/mishamsk/mina/internal/apptest"
)

func TestDatabaseValidationNamesBrokenBankLinesAndMatchLinks(t *testing.T) {
	for damage, want := range map[apptest.DatabaseDamage]string{
		apptest.TwoBankLinesWithOneID:                  "error: invariant: two bank lines share a provider id\n",
		apptest.ApprovedMatchLinkWithoutAbsorbedRecord: "error: invariant: match_link names an absorbed record without being approved, or is approved without naming one\n",
	} {
		if report := apptest.ValidateDamagedDatabase(t, damage); report != want {
			t.Errorf("validation report = %q, want %q", report, want)
		}
	}
}
