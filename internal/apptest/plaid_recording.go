package apptest

import (
	"bytes"
	"embed"
	"encoding/json"
	"io"
	"io/fs"
	"net/http"
	"path"
	"reflect"
	"sync"
	"testing"
	"time"
)

//go:embed testdata/plaid
var trackedPlaidRecordings embed.FS

// plaidRecordings holds one file for each recorded scenario. Only record mode looks anywhere but in the tracked files.
var plaidRecordings fs.FS = trackedPlaidRecordings

const plaidRecordingsDirectory = "testdata/plaid"

// PlaidSource answers the real provider's requests to Plaid.
type PlaidSource interface {
	http.RoundTripper
	// ChangeAnswers returns every successful answer to a read of changes so far, as it was sent.
	ChangeAnswers() [][]byte
}

// WithPlaidSource routes every Plaid request of the real provider to source.
func WithPlaidSource(source PlaidSource) Option {
	return func(opts *clientOptions) {
		opts.runtimeOptions.Dependencies.PlaidHTTPClient = &http.Client{Transport: source}
	}
}

// PlaidSetup is what a recorded scenario needs from Sandbox before it starts. The calls that prepare it are not recorded.
type PlaidSetup struct {
	// User is Sandbox's test user of the prepared connection; without one the scenario starts without a connection.
	User string
	// HistoryDays is how much history the connection has; zero means Plaid's usual 90 days.
	HistoryDays int
	// NeedsRepair makes the bank ask for a new sign-in.
	NeedsRepair bool
}

// PlaidScenario is one conversation with Plaid, live in record mode and from its recording everywhere else.
type PlaidScenario struct {
	PlaidSource
	// Connection is the one the scenario starts from; it is the zero value for a scenario that starts without any.
	Connection PlaidConnection
	// Now is the time of the recording.
	Now time.Time

	signIn      func(address string)
	addActivity func()
}

// SignIn has a person complete the sign-in page at address. A recording already holds the result.
func (s *PlaidScenario) SignIn(address string) {
	if s.signIn != nil {
		s.signIn(address)
	}
}

// AddActivity makes something new happen on the bank's side. A recording already holds what it was.
func (s *PlaidScenario) AddActivity() {
	if s.addActivity != nil {
		s.addActivity()
	}
}

// plaidRecording is the file of one recorded scenario. Placeholders stand for every live value in it.
type plaidRecording struct {
	Note       plaidRecordingNote `json:"note"`
	Connection *PlaidConnection   `json:"connection,omitempty"`
	Exchanges  []plaidExchange    `json:"exchanges"`
}

type plaidRecordingNote struct {
	Bank       string    `json:"bank"`
	TestUser   string    `json:"test_user"`
	RecordedAt time.Time `json:"recorded_at"`
	SDK        string    `json:"sdk"`
}

// plaidExchange is one request and its answer. Neither keeps a header.
type plaidExchange struct {
	Path    string `json:"path"`
	Request any    `json:"request"`
	Status  int    `json:"status"`
	Answer  any    `json:"answer"`
}

// decodePlaidJSON is how a body is compared and kept: without its layout, and with every number as it was written.
func decodePlaidJSON(body []byte) (any, error) {
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	var decoded any
	err := decoder.Decode(&decoded)

	return decoded, err
}

// plaidReplay gives the recorded answers in their order.
type plaidReplay struct {
	t         testing.TB
	mu        sync.Mutex
	exchanges []plaidExchange
	next      int
	changes   [][]byte
}

// ReplayPlaid replays the recording of a scenario. Every answer is used once, in order. A request that differs from the recorded
// one fails the test, and so does an answer that was not used.
func ReplayPlaid(t *testing.T, name string) *PlaidScenario {
	t.Helper()
	content, err := fs.ReadFile(plaidRecordings, path.Join(plaidRecordingsDirectory, name+".json"))
	if err != nil {
		t.Fatalf("read a Plaid recording: %v", err)
	}
	var recording plaidRecording
	decoder := json.NewDecoder(bytes.NewReader(content))
	decoder.UseNumber()
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&recording); err != nil {
		t.Fatalf("decode Plaid recording %s: %v", name, err)
	}
	replay := &plaidReplay{t: t, exchanges: recording.Exchanges}
	t.Cleanup(func() {
		if unused := len(replay.exchanges) - replay.next; unused != 0 {
			t.Errorf("%d answers of Plaid recording %s were not used", unused, name)
		}
	})
	scenario := &PlaidScenario{PlaidSource: replay, Now: recording.Note.RecordedAt}
	if recording.Connection != nil {
		scenario.Connection = *recording.Connection
	}

	return scenario
}

// ChangeAnswers returns every successful answer to a read of changes so far.
func (r *plaidReplay) ChangeAnswers() [][]byte {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([][]byte(nil), r.changes...)
}

// RoundTrip gives the next recorded answer to the request that it was recorded for.
func (r *plaidReplay) RoundTrip(request *http.Request) (*http.Response, error) {
	sent, err := io.ReadAll(request.Body)
	if err != nil {
		return nil, err
	}
	got, err := decodePlaidJSON(sent)
	if err != nil {
		return nil, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.next == len(r.exchanges) {
		r.t.Errorf("Plaid request %d to %s comes after the last recorded one", r.next+1, request.URL.Path)
		return nil, io.ErrUnexpectedEOF
	}
	recorded := r.exchanges[r.next]
	r.next++
	if request.URL.Path != recorded.Path || !reflect.DeepEqual(got, recorded.Request) {
		r.t.Errorf("Plaid request %d is %s to %s, recorded is %v to %s", r.next, sent, request.URL.Path, recorded.Request, recorded.Path)
	}
	answer, err := json.Marshal(recorded.Answer)
	if err != nil {
		return nil, err
	}
	if recorded.Path == plaidChangesPath && recorded.Status == http.StatusOK {
		r.changes = append(r.changes, answer)
	}

	return plaidResponse(request, recorded.Status, answer), nil
}

func plaidResponse(request *http.Request, status int, body []byte) *http.Response {
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(bytes.NewReader(body)),
		Request:    request,
	}
}
