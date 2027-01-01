package apptest

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/mishamsk/mina/internal/appconfig"
	"github.com/mishamsk/mina/internal/runtime"
)

// DatabaseDamage is a state of the accounting database that REST cannot produce.
type DatabaseDamage string

const (
	// TwoBankLinesWithOneID gives two bank lines the same provider id.
	TwoBankLinesWithOneID DatabaseDamage = `
UPDATE fixture.main.journal_record SET external_system = 'plaid', external_id = 'shared';
INSERT INTO fixture.main.import_details (record_id, status, bank_date, amount, currency)
SELECT record_id, 'POSTED', DATE '2026-01-15', -12.50, 'USD' FROM fixture.main.journal_record`
	// ApprovedMatchLinkWithoutAbsorbedRecord approves a match link that names no absorbed record.
	ApprovedMatchLinkWithoutAbsorbedRecord DatabaseDamage = `
INSERT INTO fixture.main.match_link (record_id, other_record_id, kind, state, is_exact, basis)
SELECT MIN(record_id), MAX(record_id), 'TYPED_ENTRY', 'APPROVED', true, 'EQUAL_AMOUNT' FROM fixture.main.journal_record`
)

// ValidateDamagedDatabase runs offline validation on a database with one transaction and the damage, and returns its report.
func ValidateDamagedDatabase(t *testing.T, damage DatabaseDamage) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "damaged.duckdb")
	client := New(t, alteredFixtureOptions(path)...)
	scenario := client.Scenario()
	scenario.BalancedTransaction(scenario.TransactionRefs())
	client.Close()
	alterFixture(t, path, string(damage))

	t.Setenv(appconfig.DatabaseEncryptionKeyEnvironment, alteredFixtureKey)
	config := appconfig.DefaultConfig()
	config.DatabasePath, config.AccountingSchema = path, "main"
	report, err := runtime.ValidateDatabase(t.Context(), config, runtime.DatabaseValidationLevelFull)
	if err != nil {
		t.Fatalf("validate damaged database: %v", err)
	}
	var written strings.Builder
	if err := report.Write(&written); err != nil {
		t.Fatalf("write validation report: %v", err)
	}

	return written.String()
}
