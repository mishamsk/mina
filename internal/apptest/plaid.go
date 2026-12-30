package apptest

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/mishamsk/mina/internal/appconfig"
)

// PlaidTestClientID and PlaidTestSecret are the made-up keys WithPlaidKeys supplies.
const (
	PlaidTestClientID = "made-up-client-id"
	PlaidTestSecret   = "made-up-secret"
)

type plaidKeys struct {
	clientID string
	secret   string
}

func (k plaidKeys) setEnvironment(t *testing.T) {
	t.Helper()
	for name, value := range map[string]string{
		appconfig.PlaidClientIDEnvironment: k.clientID,
		appconfig.PlaidSecretEnvironment:   k.secret,
	} {
		if err := os.Setenv(name, value); err != nil {
			t.Fatalf("set test %s: %v", name, err)
		}
	}
}

// WithPlaidKeys supplies both made-up Plaid keys through the test app's process environment.
func WithPlaidKeys() Option {
	return WithPlaidKeyValues(PlaidTestClientID, PlaidTestSecret)
}

// WithPlaidKeyValues supplies chosen Plaid keys; an empty value is a missing key.
func WithPlaidKeyValues(clientID string, secret string) Option {
	return func(opts *clientOptions) {
		opts.plaidKeys = &plaidKeys{clientID: clientID, secret: secret}
	}
}

// WithPlaidEnvironment selects the Plaid environment through app config.
func WithPlaidEnvironment(environment string) Option {
	return func(opts *clientOptions) {
		opts.config.Plaid.Environment = environment
	}
}

// PlaidConnection is one connection of a prepared Plaid provider configuration.
type PlaidConnection struct {
	Handle          string             `json:"handle"`
	AccessToken     string             `json:"access_token"`
	ItemID          string             `json:"item_id"`
	InstitutionID   string             `json:"institution_id"`
	InstitutionName string             `json:"institution_name"`
	Environment     string             `json:"environment"`
	ClientIDDigest  string             `json:"client_id_digest"`
	BankAccounts    []PlaidBankAccount `json:"bank_accounts"`
}

// PlaidBankAccount is one bank account of a prepared connection. An empty mapping is undecided.
type PlaidBankAccount struct {
	AccountID  string         `json:"account_id"`
	Name       string         `json:"name"`
	LastDigits string         `json:"last_digits,omitempty"`
	Type       string         `json:"type"`
	Subtype    string         `json:"subtype,omitempty"`
	Mapping    map[string]any `json:"mapping"`
}

// PlaidClientIDDigest is the form in which provider configuration records the client id a connection was made with.
func PlaidClientIDDigest(clientID string) string {
	digest := sha256.Sum256([]byte(clientID))
	return hex.EncodeToString(digest[:])
}

// PreparedPlaidConnection returns a Sandbox connection made with the made-up client id.
// Every id in it starts with name, so that tests can look for any of them in an answer.
func PreparedPlaidConnection(name string, accounts ...PlaidBankAccount) PlaidConnection {
	return PlaidConnection{
		Handle: name, AccessToken: name + "-access-token", ItemID: name + "-item",
		InstitutionID: name + "-institution", InstitutionName: "Bank of " + name,
		Environment: "sandbox", ClientIDDigest: PlaidClientIDDigest(PlaidTestClientID), BankAccounts: accounts,
	}
}

// PlaidTestHouseholdID is the household id of every prepared Plaid provider configuration.
const PlaidTestHouseholdID = "made-up-household"

// WithPlaidConnections places a provider configuration that holds connections in the client's config directory.
func WithPlaidConnections(connections ...PlaidConnection) Option {
	content, err := json.MarshalIndent(map[string]any{
		"version":  1,
		"document": map[string]any{"household_id": PlaidTestHouseholdID, "connections": connections},
	}, "", "  ")
	if err != nil {
		panic(err)
	}
	return WithPlaidConfiguration(string(content))
}

// WithPlaidConfiguration places content as Plaid's provider configuration in the client's config directory.
func WithPlaidConfiguration(content string) Option {
	return func(opts *clientOptions) {
		opts.plaidConfiguration = []byte(content)
	}
}

func plaidConfigurationPath(configDirectory string) string {
	return filepath.Join(configDirectory, "provider-plaid.json")
}

func writePlaidConfiguration(t *testing.T, configDirectory string, content []byte) {
	t.Helper()
	if err := os.WriteFile(plaidConfigurationPath(configDirectory), content, 0o600); err != nil {
		t.Fatalf("write Plaid provider configuration: %v", err)
	}
}

// ConfigDirectory returns the directory that holds the app's config-file location.
func (c *Client) ConfigDirectory() string {
	c.t.Helper()
	return c.configDirectory
}

// PlaidConfiguration returns the bytes of Plaid's provider configuration.
func (c *Client) PlaidConfiguration() []byte {
	c.t.Helper()
	content, err := os.ReadFile(plaidConfigurationPath(c.configDirectory))
	if err != nil {
		c.t.Fatalf("read Plaid provider configuration: %v", err)
	}
	return content
}
