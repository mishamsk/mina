package apptest

import (
	"cmp"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"net/http"
	"reflect"
	"slices"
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

// plaidChangesPath is the endpoint that reads changes.
const plaidChangesPath = "/transactions/sync"

// PlaidAnswer is one scripted answer in Plaid's wire format.
type PlaidAnswer struct {
	status int
	body   map[string]any
	hold   *PlaidHold
}

// PlaidHold keeps one scripted answer back while the test does something else.
type PlaidHold struct {
	reached chan struct{}
	release chan struct{}
}

// Held returns the answer with a hold on it. An answer is held once.
func (a PlaidAnswer) Held() (PlaidAnswer, *PlaidHold) {
	a.hold = &PlaidHold{reached: make(chan struct{}), release: make(chan struct{})}
	return a, a.hold
}

// WaitUntilReached returns when the app waits for the held answer.
func (h *PlaidHold) WaitUntilReached(t testing.TB) {
	t.Helper()
	AwaitSignal(t, h.reached, "request for the held Plaid answer")
}

// Release sends the held answer.
func (h *PlaidHold) Release() {
	close(h.release)
}

// PlaidItem answers /item/get for an Item without an error; an empty consentExpiresAt is a consent without an end.
func PlaidItem(consentExpiresAt string) PlaidAnswer {
	return plaidItem(consentExpiresAt, nil)
}

// PlaidItemInError answers /item/get with a success that reports an error inside the Item.
func PlaidItemInError(errorType string, errorCode string) PlaidAnswer {
	itemError := plaidErrorBody(errorType, errorCode)
	// Only an answer that is itself an error has a request id beside the error.
	delete(itemError, "request_id")

	return plaidItem("", itemError)
}

func plaidItem(consentExpiresAt string, itemError map[string]any) PlaidAnswer {
	item := map[string]any{
		"item_id": "answered-item", "institution_id": "answered-institution", "institution_name": "Answered Bank", "webhook": "",
		"available_products": []string{"balance"}, "billed_products": []string{"transactions"}, "products": []string{"transactions"},
		"consent_expiration_time": nil, "update_type": "background", "error": nil, "created_at": "2026-06-01T12:00:00Z",
	}
	if consentExpiresAt != "" {
		item["consent_expiration_time"] = consentExpiresAt
	}
	if itemError != nil {
		item["error"] = itemError
	}
	updates := map[string]any{"last_successful_update": "2026-08-14T06:00:00Z", "last_failed_update": nil}
	return PlaidAnswer{status: http.StatusOK, body: map[string]any{
		"item": item, "status": map[string]any{"last_webhook": nil, "transactions": updates}, "request_id": PlaidTestRequestID,
	}}
}

// PlaidAccount is one account of a scripted /accounts/get answer.
type PlaidAccount struct {
	AccountID string
	// Name and LastDigits are made up when empty, for tests that look at balances only.
	Name       string
	LastDigits string
	Type       string
	Subtype    string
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
			"account_id": account.AccountID, "name": cmp.Or(account.Name, "Answered account"), "official_name": nil,
			"mask": cmp.Or(account.LastDigits, "9999"),
			"type": account.Type, "subtype": orNull(account.Subtype), "balances": balances,
		})
	}
	return PlaidAnswer{status: http.StatusOK, body: map[string]any{"accounts": listed, "request_id": PlaidTestRequestID}}
}

// PlaidLine is one transaction as Plaid lists it: a positive amount leaves the account.
type PlaidLine struct {
	ID        string
	AccountID string
	// Amount is a JSON number.
	Amount string
	// Currency is the official code, USD when both are empty; Unofficial replaces it for a line without one.
	Currency   string
	Unofficial string
	Date       string
	// Datetime, AuthorizedDate, and AuthorizedDatetime are null when empty, as most banks leave them.
	Datetime            string
	AuthorizedDate      string
	AuthorizedDatetime  string
	Name                string
	OriginalDescription string
	Merchant            string
	Category            string
	Pending             bool
	// Replaces is the id of the pending line that this one takes the place of.
	Replaces string
	// Extra holds fields that the SDK does not know.
	Extra map[string]any
}

// orNull is how Plaid leaves out a text.
func orNull(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func (l PlaidLine) body() map[string]any {
	body := map[string]any{
		"transaction_id": l.ID, "account_id": l.AccountID, "amount": json.Number(l.Amount), "date": l.Date, "datetime": orNull(l.Datetime),
		"authorized_date": orNull(l.AuthorizedDate), "authorized_datetime": orNull(l.AuthorizedDatetime),
		"iso_currency_code": cmp.Or(l.Currency, "USD"), "unofficial_currency_code": nil,
		"name": l.Name, "original_description": orNull(l.OriginalDescription), "merchant_name": orNull(l.Merchant),
		"personal_finance_category": nil, "pending": l.Pending, "pending_transaction_id": orNull(l.Replaces),
		"payment_channel": "in store", "payment_meta": map[string]any{}, "location": map[string]any{}, "counterparties": []any{},
	}
	if l.Unofficial != "" {
		body["iso_currency_code"], body["unofficial_currency_code"] = nil, l.Unofficial
	}
	if l.Category != "" {
		body["personal_finance_category"] = map[string]any{"primary": "MADE_UP", "detailed": l.Category, "confidence_level": "HIGH"}
	}
	maps.Copy(body, l.Extra)
	return body
}

// PlaidAddedLines returns the lines that a /transactions/sync answer lists as added, whichever source gave it.
func PlaidAddedLines(t testing.TB, answer []byte) []PlaidLine {
	t.Helper()
	var page struct {
		Added []struct {
			ID                  string      `json:"transaction_id"`
			AccountID           string      `json:"account_id"`
			Amount              json.Number `json:"amount"`
			Currency            string      `json:"iso_currency_code"`
			Unofficial          string      `json:"unofficial_currency_code"`
			Date                string      `json:"date"`
			Datetime            string      `json:"datetime"`
			AuthorizedDate      string      `json:"authorized_date"`
			AuthorizedDatetime  string      `json:"authorized_datetime"`
			Name                string      `json:"name"`
			OriginalDescription string      `json:"original_description"`
			Merchant            string      `json:"merchant_name"`
			Category            struct {
				Detailed string `json:"detailed"`
			} `json:"personal_finance_category"`
			Pending  bool   `json:"pending"`
			Replaces string `json:"pending_transaction_id"`
		} `json:"added"`
	}
	if err := json.Unmarshal(answer, &page); err != nil {
		t.Fatalf("decode the lines of a Plaid answer: %v", err)
	}
	lines := make([]PlaidLine, 0, len(page.Added))
	for _, added := range page.Added {
		lines = append(lines, PlaidLine{
			ID: added.ID, AccountID: added.AccountID, Amount: added.Amount.String(), Currency: added.Currency, Unofficial: added.Unofficial,
			Date: added.Date, Datetime: added.Datetime, AuthorizedDate: added.AuthorizedDate, AuthorizedDatetime: added.AuthorizedDatetime,
			Name: added.Name, OriginalDescription: added.OriginalDescription, Merchant: added.Merchant, Category: added.Category.Detailed,
			Pending: added.Pending, Replaces: added.Replaces,
		})
	}
	return lines
}

// RequirePlaidObject compares a raw payload with the whole object that source last listed for the line, every number as it was written.
// A failure names fields only, because an object can come from a recording.
func RequirePlaidObject(t testing.TB, source PlaidSource, lineID string, payload json.RawMessage) {
	t.Helper()
	var listed map[string]any
	for _, answer := range source.ChangeAnswers() {
		decoded, err := decodePlaidJSON(answer)
		if err != nil {
			t.Fatalf("decode a Plaid answer: %v", err)
		}
		page := decoded.(map[string]any)
		for _, line := range slices.Concat(page["added"].([]any), page["modified"].([]any)) {
			if object := line.(map[string]any); object["transaction_id"] == lineID {
				listed = object
			}
		}
	}
	if listed == nil || len(payload) == 0 {
		t.Fatalf("bank line %s: listed by the source %t, raw payload of %d bytes", lineID, listed != nil, len(payload))
	}
	decoded, err := decodePlaidJSON(payload)
	if err != nil {
		t.Fatalf("bank line %s: decode its raw payload: %v", lineID, err)
	}
	kept := decoded.(map[string]any)
	for _, name := range slices.Concat(slices.Collect(maps.Keys(listed)), slices.Collect(maps.Keys(kept))) {
		sent, isSent := listed[name]
		got, isKept := kept[name]
		if isSent != isKept || !reflect.DeepEqual(sent, got) {
			t.Errorf("bank line %s: raw payload differs from the source's object in %s", lineID, name)
		}
	}
}

// PlaidPage is one page of changes. The zero value is a last page without any, from a bank whose history is complete.
type PlaidPage struct {
	Added    []PlaidLine
	Modified []PlaidLine
	Removed  []string
	// Next is the position after this page, and HasMore says that Plaid holds another page there.
	Next    string
	HasMore bool
	// Status is transactions_update_status, HISTORICAL_UPDATE_COMPLETE when empty.
	Status string
}

// PlaidChanges answers /transactions/sync.
func PlaidChanges(page PlaidPage) PlaidAnswer {
	lines := func(listed []PlaidLine) []map[string]any {
		bodies := make([]map[string]any, 0, len(listed))
		for _, line := range listed {
			bodies = append(bodies, line.body())
		}
		return bodies
	}
	removed := make([]map[string]any, 0, len(page.Removed))
	for _, id := range page.Removed {
		removed = append(removed, map[string]any{"transaction_id": id, "account_id": "answered-account"})
	}
	return PlaidAnswer{status: http.StatusOK, body: map[string]any{
		"transactions_update_status": cmp.Or(page.Status, "HISTORICAL_UPDATE_COMPLETE"), "accounts": []any{},
		"added": lines(page.Added), "modified": lines(page.Modified), "removed": removed,
		"next_cursor": page.Next, "has_more": page.HasMore, "request_id": PlaidTestRequestID,
	}}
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
	// Left says that the person finished without signing in.
	Left bool
	// Result is what a completed sign-in carries, a repair too.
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

// PlaidLinkSessions answers /link/token/get. Plaid leaves out what is not there yet: the sessions, the end of one, and its exit.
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
			"link_session_id": "made-up-link-session", "started_at": "2026-08-14T12:01:00Z",
			"events": []any{}, "results": results,
		}
		if session.Left {
			visit["exit"] = map[string]any{"error": nil, "metadata": map[string]any{"status": "requires_credentials"}}
		}
		if session.FinishedAt != "" {
			visit["finished_at"] = session.FinishedAt
		}
		listed = append(listed, visit)
	}
	body := map[string]any{
		"link_token": "answered-link-token", "created_at": "2026-08-14T12:00:00Z", "expiration": "2026-08-14T12:30:00Z",
		"metadata":   map[string]any{"initial_products": []string{"transactions"}, "country_codes": []string{"US"}, "client_name": "Mina"},
		"request_id": PlaidTestRequestID,
	}
	if len(listed) > 0 {
		body["link_sessions"] = listed
	}

	return PlaidAnswer{status: http.StatusOK, body: body}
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
	// position is where a read of changes begins; it is empty for a read from the start.
	position string
}

// FakePlaid is a scripted bank behind the real Plaid provider and SDK: it answers each endpoint by the request's token, and
// changes also by their position. Several answers are given in turn. The last one stays in place until it is replaced, and a
// request without an answer fails the test.
type FakePlaid struct {
	t        testing.TB
	mu       sync.Mutex
	answers  map[plaidCall][]PlaidAnswer
	requests []PlaidRequest
	// changes are the answers to reads of changes, as they were sent.
	changes [][]byte
}

// NewFakePlaid returns a scripted bank with no answers.
func NewFakePlaid(t testing.TB) *FakePlaid {
	return &FakePlaid{t: t, answers: map[plaidCall][]PlaidAnswer{}}
}

// WithFakePlaid routes every Plaid request of the real provider to fake.
func WithFakePlaid(fake *FakePlaid) Option {
	return WithPlaidSource(fake)
}

// AnswerItem scripts /item/get for a prepared connection.
func (f *FakePlaid) AnswerItem(connection PlaidConnection, answer PlaidAnswer) {
	f.answer(plaidCall{path: "/item/get", token: connection.AccessToken}, answer)
}

// AnswerAccounts scripts /accounts/get for a prepared connection.
func (f *FakePlaid) AnswerAccounts(connection PlaidConnection, answer PlaidAnswer) {
	f.answer(plaidCall{path: "/accounts/get", token: connection.AccessToken}, answer)
}

// AnswerHealthy scripts a connection that needs no repair and has no balances.
func (f *FakePlaid) AnswerHealthy(connections ...PlaidConnection) {
	for _, connection := range connections {
		f.AnswerItem(connection, PlaidItem(""))
		f.AnswerAccounts(connection, PlaidAccounts())
	}
}

// AnswerChanges scripts /transactions/sync for a prepared connection and the position its request carries, which is empty for
// a read from the start.
func (f *FakePlaid) AnswerChanges(connection PlaidConnection, position string, answers ...PlaidAnswer) {
	f.answer(plaidCall{path: plaidChangesPath, token: connection.AccessToken, position: position}, answers...)
}

// AnswerRemove scripts /item/remove for a prepared connection.
func (f *FakePlaid) AnswerRemove(connection PlaidConnection, answer PlaidAnswer) {
	f.answer(plaidCall{path: "/item/remove", token: connection.AccessToken}, answer)
}

// AnswerLinkStart scripts /link/token/create for a sign-in that connects a bank.
func (f *FakePlaid) AnswerLinkStart(answer PlaidAnswer) {
	f.answer(plaidCall{path: "/link/token/create"}, answer)
}

// AnswerRepairStart scripts /link/token/create for a sign-in that repairs a prepared connection.
func (f *FakePlaid) AnswerRepairStart(connection PlaidConnection, answer PlaidAnswer) {
	f.answer(plaidCall{path: "/link/token/create", token: connection.AccessToken}, answer)
}

// AnswerLinkCheck scripts /link/token/get for the sign-in of linkToken.
func (f *FakePlaid) AnswerLinkCheck(linkToken string, answer PlaidAnswer) {
	f.answer(plaidCall{path: "/link/token/get", token: linkToken}, answer)
}

// AnswerExchange scripts /item/public_token/exchange for publicToken.
func (f *FakePlaid) AnswerExchange(publicToken string, answer PlaidAnswer) {
	f.answer(plaidCall{path: "/item/public_token/exchange", token: publicToken}, answer)
}

func (f *FakePlaid) answer(call plaidCall, answers ...PlaidAnswer) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.answers[call] = answers
}

// next takes the call's answer; the last one of several stays for every later request.
func (f *FakePlaid) next(call plaidCall, request PlaidRequest) (PlaidAnswer, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.requests = append(f.requests, request)
	answers := f.answers[call]
	if len(answers) == 0 {
		return PlaidAnswer{}, false
	}
	if len(answers) > 1 {
		f.answers[call] = answers[1:]
	}
	return answers[0], true
}

// Requests returns every request received so far.
func (f *FakePlaid) Requests() []PlaidRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]PlaidRequest(nil), f.requests...)
}

// ChangeAnswers returns every successful answer to a read of changes so far, as it was sent.
func (f *FakePlaid) ChangeAnswers() [][]byte {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([][]byte(nil), f.changes...)
}

// RoundTrip records the request and gives the scripted answer.
func (f *FakePlaid) RoundTrip(request *http.Request) (*http.Response, error) {
	sent, err := io.ReadAll(request.Body)
	if err != nil {
		return nil, err
	}
	var named struct {
		AccessToken string `json:"access_token"`
		LinkToken   string `json:"link_token"`
		PublicToken string `json:"public_token"`
		Cursor      string `json:"cursor"`
	}
	if err := json.Unmarshal(sent, &named); err != nil {
		return nil, err
	}
	answer, scripted := f.next(
		plaidCall{path: request.URL.Path, token: cmp.Or(named.AccessToken, named.LinkToken, named.PublicToken), position: named.Cursor},
		PlaidRequest{
			Host: request.URL.Host, Path: request.URL.Path, Body: strings.TrimSpace(string(sent)),
			ClientID: request.Header.Get("PLAID-CLIENT-ID"), Secret: request.Header.Get("PLAID-SECRET"), Version: request.Header.Get("Plaid-Version"),
		},
	)
	if !scripted {
		f.t.Errorf("Plaid request to %s from position %q has no scripted answer", request.URL.Path, named.Cursor)
	}
	if answer.hold != nil {
		close(answer.hold.reached)
		select {
		case <-answer.hold.release:
		case <-request.Context().Done():
			return nil, request.Context().Err()
		}
	}
	if answer.status == 0 {
		return nil, errors.New("no answer from the scripted Plaid")
	}
	encoded, err := json.Marshal(answer.body)
	if err != nil {
		return nil, err
	}
	if request.URL.Path == plaidChangesPath && answer.status == http.StatusOK {
		f.mu.Lock()
		f.changes = append(f.changes, encoded)
		f.mu.Unlock()
	}
	return plaidResponse(request, answer.status, encoded), nil
}

// unexpectedPlaidTransport fails any Plaid request from a test that did not install a fake, so no test reaches Plaid.
type unexpectedPlaidTransport struct {
	t testing.TB
}

func (u unexpectedPlaidTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	u.t.Errorf("unexpected Plaid request to %s; install apptest.WithFakePlaid", request.URL.Path)
	return nil, errors.New("unexpected Plaid request")
}
