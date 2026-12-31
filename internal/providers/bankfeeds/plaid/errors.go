package plaid

import (
	"errors"

	sdk "github.com/plaid/plaid-go/v52"

	"github.com/mishamsk/mina/internal/services"
	"github.com/mishamsk/mina/internal/services/bankfeeds"
)

// plaidAnswer returns the error body Plaid answered with, or nil when no such answer came.
func plaidAnswer(err error) *sdk.PlaidError {
	var answered interface{ GetBody() *sdk.PlaidError }
	if errors.As(err, &answered) {
		return answered.GetBody()
	}
	return nil
}

// itemGone tells that Plaid no longer knows the connection.
func itemGone(answer *sdk.PlaidError) bool {
	switch answer.GetErrorCode() {
	case "ITEM_NOT_FOUND", "ITEM_CONCURRENTLY_DELETED", "INVALID_ACCESS_TOKEN":
		return true
	default:
		return false
	}
}

// signInRequired tells that the person has to sign in at the bank again.
func signInRequired(answer *sdk.PlaidError) bool {
	switch answer.GetErrorCode() {
	case "ITEM_LOGIN_REQUIRED", "ITEM_LOCKED", "PASSWORD_RESET_REQUIRED", "USER_SETUP_REQUIRED", "ACCESS_NOT_GRANTED", "USER_PERMISSION_REVOKED":
		return true
	default:
		return false
	}
}

// errorKind is the meaning of every other failure; answer is nil when Plaid gave none.
func errorKind(answer *sdk.PlaidError) bankfeeds.ErrorKind {
	switch {
	case answer.GetErrorCode() == "INVALID_API_KEYS" || answer.GetErrorCode() == "UNAUTHORIZED_ENVIRONMENT":
		return bankfeeds.ErrorNotConfigured
	case answer.GetErrorCode() == "INVALID_FIELD":
		// Of everything a request holds, only the position comes from an earlier answer.
		return bankfeeds.ErrorPositionNotAccepted
	case answer.GetErrorType() == sdk.PlaidErrorTypeInstitutionError:
		return bankfeeds.ErrorBankUnavailable
	default:
		return bankfeeds.ErrorTryLater
	}
}

// refused says in Mina's words why Plaid did not do what a person asked for.
func refused(answer *sdk.PlaidError) error {
	if answer.GetErrorCode() == "TRIAL_CONNECTION_LIMIT" {
		return services.Conflict("the connection limit of the Plaid plan is reached; disconnecting a bank does not return a connection, so Plaid's dashboard is the place to change the plan")
	}
	if itemGone(answer) {
		return services.Conflict("Plaid no longer has this connection; disconnect it and connect the bank again")
	}
	switch errorKind(answer) {
	case bankfeeds.ErrorNotConfigured:
		return services.Conflict("Plaid rejected the keys of this Mina for the running environment")
	case bankfeeds.ErrorBankUnavailable:
		return services.Conflict("Plaid cannot reach the bank now; try again later")
	default:
		return services.Conflict("Plaid gave no usable answer; try again later")
	}
}
