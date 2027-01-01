package plaid

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"github.com/mishamsk/mina/internal/services/bankfeeds"
	"github.com/mishamsk/mina/internal/services/providerconfig"
	"github.com/mishamsk/mina/internal/services/values"
)

// Configuration declares Plaid's provider-configuration document.
var Configuration = providerconfig.Declaration{ProviderID: "plaid", Version: 1}

type document struct {
	HouseholdID string       `json:"household_id"`
	Connections []connection `json:"connections"`
}

// check refuses a document that holds a connection Mina could neither name nor use.
func (d document) check() error {
	for _, stored := range d.Connections {
		if stored.Handle == "" || stored.AccessToken == "" || stored.ItemID == "" {
			return errors.New("provider configuration holds a connection without its handle, access token, or Item id")
		}
	}
	return nil
}

type connection struct {
	Handle          string        `json:"handle"`
	AccessToken     string        `json:"access_token"`
	ItemID          string        `json:"item_id"`
	InstitutionID   string        `json:"institution_id"`
	InstitutionName string        `json:"institution_name"`
	Environment     string        `json:"environment"`
	ClientIDDigest  string        `json:"client_id_digest"`
	BankAccounts    []bankAccount `json:"bank_accounts"`
}

type bankAccount struct {
	AccountID  string  `json:"account_id"`
	Name       string  `json:"name"`
	LastDigits string  `json:"last_digits,omitempty"`
	Type       string  `json:"type"`
	Subtype    string  `json:"subtype,omitempty"`
	Mapping    mapping `json:"mapping"`
}

// mapping is undecided while it is empty.
type mapping struct {
	DoNotImport bool           `json:"do_not_import,omitempty"`
	Account     *mappedAccount `json:"account,omitempty"`
}

type mappedAccount struct {
	ID        int64     `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	Name      string    `json:"name"`
	FirstDay  civilDay  `json:"first_day"`
}

type civilDay struct {
	values.CivilDate
}

func (d civilDay) MarshalText() ([]byte, error) {
	return []byte(d.String()), nil
}

func (d *civilDay) UnmarshalText(text []byte) (err error) {
	d.CivilDate, err = values.ParseCivilDate(string(text))
	return err
}

func (m mapping) view() bankfeeds.Mapping {
	switch {
	case m.Account != nil:
		return bankfeeds.Mapping{State: bankfeeds.MappingMapped, AccountID: &m.Account.ID, FirstDay: &m.Account.FirstDay.CivilDate}
	case m.DoNotImport:
		return bankfeeds.Mapping{State: bankfeeds.MappingDoNotImport}
	default:
		return bankfeeds.Mapping{State: bankfeeds.MappingUndecided}
	}
}

// clientIDDigest tells whether a connection was made with the running client id without storing that id.
func clientIDDigest(clientID string) string {
	digest := sha256.Sum256([]byte(clientID))
	return hex.EncodeToString(digest[:])
}
