package plaid

import (
	"errors"
	"time"

	"github.com/mishamsk/mina/internal/services/bankfeeds"
	"github.com/mishamsk/mina/internal/services/providerconfig"
	"github.com/mishamsk/mina/internal/services/values"
)

// Configuration declares Plaid's provider-configuration document.
var Configuration = providerconfig.Declaration{ProviderID: "plaid", Version: 1}

type document struct {
	Connections []connection `json:"connections"`
}

// check refuses a document that holds a connection or a bank account Mina could neither name nor use.
func (d document) check() error {
	for _, stored := range d.Connections {
		if stored.Handle == "" || stored.AccessToken == "" || stored.ItemID == "" {
			return errors.New("provider configuration holds a connection without its handle, access token, or Item id")
		}
		for _, account := range stored.BankAccounts {
			if account.Handle == "" {
				return errors.New("provider configuration holds a bank account without its handle")
			}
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
	BankAccounts    []bankAccount `json:"bank_accounts"`
}

type bankAccount struct {
	Handle     string  `json:"handle"`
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

func mappingOf(choice bankfeeds.Mapping) mapping {
	stored := mapping{DoNotImport: choice.State == bankfeeds.MappingDoNotImport}
	if choice.Account != nil {
		stored.Account = &mappedAccount{
			ID: choice.Account.ID, CreatedAt: choice.Account.CreatedAt, Name: choice.Account.Name, FirstDay: civilDay{choice.Account.FirstDay},
		}
	}
	return stored
}

func (m mapping) view() bankfeeds.Mapping {
	switch {
	case m.Account != nil:
		return bankfeeds.Mapping{State: bankfeeds.MappingMapped, Account: &bankfeeds.MappedAccount{
			MinaAccount: bankfeeds.MinaAccount{ID: m.Account.ID, CreatedAt: m.Account.CreatedAt, Name: m.Account.Name},
			FirstDay:    m.Account.FirstDay.CivilDate,
		}}
	case m.DoNotImport:
		return bankfeeds.Mapping{State: bankfeeds.MappingDoNotImport}
	default:
		return bankfeeds.Mapping{State: bankfeeds.MappingUndecided}
	}
}
