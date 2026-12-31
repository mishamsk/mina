package apptest

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
)

// PlaidRequest is one request the app sent to Plaid.
type PlaidRequest struct {
	Host     string
	Path     string
	ClientID string
	Secret   string
	Version  string
	// Body is the JSON as it was sent.
	Body string
}

// PlaidTestErrorMessage and PlaidTestRequestID are in every scripted Plaid error, so that a test can look for raw errors.
const (
	PlaidTestErrorMessage = "made-up raw Plaid message"
	PlaidTestRequestID    = "made-up-plaid-request-id"
)

// PlaidAnswer is one scripted answer in Plaid's wire format.
type PlaidAnswer struct {
	status int
	body   map[string]any
}

// PlaidItem answers /item/get for an Item without an error; an empty consentExpiresAt is a consent without an end.
func PlaidItem(consentExpiresAt string) PlaidAnswer {
	return plaidItem(consentExpiresAt, nil)
}

// PlaidItemInError answers /item/get with a success that reports an error inside the Item.
func PlaidItemInError(errorType string, errorCode string) PlaidAnswer {
	return plaidItem("", plaidErrorBody(errorType, errorCode))
}

func plaidItem(consentExpiresAt string, itemError map[string]any) PlaidAnswer {
	item := map[string]any{
		"item_id": "answered-item", "institution_id": "answered-institution", "institution_name": "Answered Bank", "webhook": "",
		"available_products": []string{"balance"}, "billed_products": []string{"transactions"}, "products": []string{"transactions"},
		"consent_expiration_time": nil, "update_type": "background", "error": nil,
	}
	if consentExpiresAt != "" {
		item["consent_expiration_time"] = consentExpiresAt
	}
	if itemError != nil {
		item["error"] = itemError
	}
	return PlaidAnswer{status: http.StatusOK, body: map[string]any{"item": item, "status": nil, "request_id": PlaidTestRequestID}}
}

// PlaidAccount is one account of a scripted /accounts/get answer.
type PlaidAccount struct {
	AccountID string
	Type      string
	// Current is the JSON number of balances.current; empty is null.
	Current string
	// Currency is the official code; Unofficial replaces it for a balance without one.
	Currency   string
	Unofficial string
}

// PlaidAccounts answers /accounts/get.
func PlaidAccounts(accounts ...PlaidAccount) PlaidAnswer {
	listed := make([]map[string]any, 0, len(accounts))
	for _, account := range accounts {
		balances := map[string]any{
			"available": nil, "current": nil, "limit": nil, "iso_currency_code": nil, "unofficial_currency_code": nil,
		}
		if account.Current != "" {
			balances["current"] = json.Number(account.Current)
		}
		if account.Currency != "" {
			balances["iso_currency_code"] = account.Currency
		}
		if account.Unofficial != "" {
			balances["unofficial_currency_code"] = account.Unofficial
		}
		listed = append(listed, map[string]any{
			"account_id": account.AccountID, "name": "Answered account", "official_name": nil, "mask": "9999",
			"type": account.Type, "subtype": nil, "balances": balances,
		})
	}
	return PlaidAnswer{status: http.StatusOK, body: map[string]any{"accounts": listed, "request_id": PlaidTestRequestID}}
}

// PlaidLinkToken answers /link/token/create for a hosted sign-in page.
func PlaidLinkToken(linkToken string, address string, expiration string) PlaidAnswer {
	return PlaidAnswer{status: http.StatusOK, body: map[string]any{
		"link_token": linkToken, "hosted_link_url": address, "expiration": expiration, "request_id": PlaidTestRequestID,
	}}
}

// PlaidLinkSession is one visit of a person to a hosted sign-in page.
type PlaidLinkSession struct {
	// FinishedAt is empty while the person is still there.
	FinishedAt string
	// Result is nil when the person has not signed in, or left without doing so.
	Result *PlaidLinkResult
}

// PlaidLinkResult is what a completed sign-in carries. Its accounts name themselves by AccountID, Name, LastDigits, Type, and
// Subtype; the rest is Mina's own.
type PlaidLinkResult struct {
	PublicToken     string
	InstitutionID   string
	InstitutionName string
	Accounts        []PlaidBankAccount
}

// PlaidLinkSessions answers /link/token/get.
func PlaidLinkSessions(sessions ...PlaidLinkSession) PlaidAnswer {
	listed := make([]map[string]any, 0, len(sessions))
	for _, session := range sessions {
		results := map[string]any{
			"item_add_results": []any{}, "cra_item_add_results": []any{}, "cra_update_results": []any{},
			"bank_income_results": []any{}, "payroll_income_results": []any{}, "document_income_results": nil,
		}
		if session.Result != nil {
			accounts := make([]map[string]any, 0, len(session.Result.Accounts))
			for _, account := range session.Result.Accounts {
				accounts = append(accounts, map[string]any{
					"id": account.AccountID, "name": account.Name, "mask": account.LastDigits, "type": account.Type,
					"subtype": account.Subtype, "verification_status": nil, "class_type": nil,
				})
			}
			results["item_add_results"] = []any{map[string]any{
				"public_token": session.Result.PublicToken, "accounts": accounts,
				"institution": map[string]any{"institution_id": session.Result.InstitutionID, "name": session.Result.InstitutionName},
			}}
		}
		visit := map[string]any{
			"link_session_id": "made-up-link-session", "started_at": "2026-08-14T12:01:00Z", "finished_at": nil,
			"events": []any{}, "results": results,
		}
		if session.FinishedAt != "" {
			visit["finished_at"] = session.FinishedAt
		}
		listed = append(listed, visit)
	}
	return PlaidAnswer{status: http.StatusOK, body: map[string]any{
		"link_token": "answered-link-token", "created_at": "2026-08-14T12:00:00Z", "expiration": "2026-08-14T12:30:00Z",
		"metadata":      map[string]any{"initial_products": []string{"transactions"}, "country_codes": []string{"US"}, "client_name": "Mina"},
		"link_sessions": listed, "request_id": PlaidTestRequestID,
	}}
}

// PlaidAccessToken answers /item/public_token/exchange.
func PlaidAccessToken(accessToken string, itemID string) PlaidAnswer {
	return PlaidAnswer{status: http.StatusOK, body: map[string]any{
		"access_token": accessToken, "item_id": itemID, "request_id": PlaidTestRequestID,
	}}
}

// PlaidRemoved answers /item/remove.
func PlaidRemoved() PlaidAnswer {
	return PlaidAnswer{status: http.StatusOK, body: map[string]any{"request_id": PlaidTestRequestID}}
}

// PlaidError answers any endpoint with one of Plaid's errors.
func PlaidError(status int, errorType string, errorCode string) PlaidAnswer {
	return PlaidAnswer{status: status, body: plaidErrorBody(errorType, errorCode)}
}

func plaidErrorBody(errorType string, errorCode string) map[string]any {
	return map[string]any{
		"error_type": errorType, "error_code": errorCode, "error_message": PlaidTestErrorMessage,
		"display_message": nil, "request_id": PlaidTestRequestID,
	}
}

// PlaidNoAnswer ends a call without an answer, as an unreachable Plaid does.
func PlaidNoAnswer() PlaidAnswer {
	return PlaidAnswer{}
}

// plaidCall tells the scripted answers of one endpoint apart by the token its request carries.
// Starting a sign-in to connect carries none.
type plaidCall struct {
	path  string
	token string
}

// FakePlaid is a scripted bank behind the real Plaid provider and SDK: it answers each endpoint by the request's token.
// An answer stays in place until it is replaced, and a request without one fails the test.
type FakePlaid struct {
	t        testing.TB
	mu       sync.Mutex
	answers  map[plaidCall]PlaidAnswer
	requests []PlaidRequest
}

// NewFakePlaid returns a scripted bank with no answers.
func NewFakePlaid(t testing.TB) *FakePlaid {
	return &FakePlaid{t: t, answers: map[plaidCall]PlaidAnswer{}}
}

// WithFakePlaid routes every Plaid request of the real provider to fake.
func WithFakePlaid(fake *FakePlaid) Option {
	return func(opts *clientOptions) {
		opts.runtimeOptions.Dependencies.PlaidHTTPClient = &http.Client{Transport: fake}
	}
}

// AnswerItem scripts /item/get for a prepared connection.
func (f *FakePlaid) AnswerItem(connection PlaidConnection, answer PlaidAnswer) {
	f.answer("/item/get", connection.AccessToken, answer)
}

// AnswerAccounts scripts /accounts/get for a prepared connection.
func (f *FakePlaid) AnswerAccounts(connection PlaidConnection, answer PlaidAnswer) {
	f.answer("/accounts/get", connection.AccessToken, answer)
}

// AnswerRemove scripts /item/remove for a prepared connection.
func (f *FakePlaid) AnswerRemove(connection PlaidConnection, answer PlaidAnswer) {
	f.answer("/item/remove", connection.AccessToken, answer)
}

// AnswerLinkStart scripts /link/token/create for a sign-in that connects a bank.
func (f *FakePlaid) AnswerLinkStart(answer PlaidAnswer) {
	f.answer("/link/token/create", "", answer)
}

// AnswerLinkCheck scripts /link/token/get for the sign-in of linkToken.
func (f *FakePlaid) AnswerLinkCheck(linkToken string, answer PlaidAnswer) {
	f.answer("/link/token/get", linkToken, answer)
}

// AnswerExchange scripts /item/public_token/exchange for publicToken.
func (f *FakePlaid) AnswerExchange(publicToken string, answer PlaidAnswer) {
	f.answer("/item/public_token/exchange", publicToken, answer)
}

func (f *FakePlaid) answer(path string, token string, answer PlaidAnswer) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.answers[plaidCall{path: path, token: token}] = answer
}

// Requests returns every request received so far.
func (f *FakePlaid) Requests() []PlaidRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]PlaidRequest(nil), f.requests...)
}

// RoundTrip records the request and gives the scripted answer.
func (f *FakePlaid) RoundTrip(request *http.Request) (*http.Response, error) {
	sent, err := io.ReadAll(request.Body)
	if err != nil {
		return nil, err
	}
	var tokens struct {
		AccessToken string `json:"access_token"`
		LinkToken   string `json:"link_token"`
		PublicToken string `json:"public_token"`
	}
	if err := json.Unmarshal(sent, &tokens); err != nil {
		return nil, err
	}
	call := plaidCall{path: request.URL.Path, token: cmp.Or(tokens.AccessToken, tokens.LinkToken, tokens.PublicToken)}
	f.mu.Lock()
	f.requests = append(f.requests, PlaidRequest{
		Host: request.URL.Host, Path: request.URL.Path, Body: strings.TrimSpace(string(sent)),
		ClientID: request.Header.Get("PLAID-CLIENT-ID"), Secret: request.Header.Get("PLAID-SECRET"), Version: request.Header.Get("Plaid-Version"),
	})
	answer, scripted := f.answers[call]
	f.mu.Unlock()
	if !scripted {
		f.t.Errorf("Plaid request to %s has no scripted answer", request.URL.Path)
	}
	if answer.status == 0 {
		return nil, errors.New("no answer from the scripted Plaid")
	}
	encoded, err := json.Marshal(answer.body)
	if err != nil {
		return nil, err
	}
	return &http.Response{
		StatusCode: answer.status,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(bytes.NewReader(encoded)),
		Request:    request,
	}, nil
}

// unexpectedPlaidTransport fails any Plaid request from a test that did not install a fake, so no test reaches Plaid.
type unexpectedPlaidTransport struct {
	t testing.TB
}

func (u unexpectedPlaidTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	u.t.Errorf("unexpected Plaid request to %s; install apptest.WithFakePlaid", request.URL.Path)
	return nil, errors.New("unexpected Plaid request")
}
