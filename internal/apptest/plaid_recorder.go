//go:build plaidrecord

package apptest

import (
	"bufio"
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/mishamsk/mina/internal/appconfig"
)

// Record mode has three processes. The one that `just plaid-record` starts holds no live value: for each scenario it starts one that
// talks to Plaid Sandbox and leaves a scrubbed candidate, and then one without keys that replays the candidate.
const (
	plaidLiveVariable       = "MINA_PLAID_RECORD_LIVE_DIRECTORY"
	plaidCandidatesVariable = "MINA_PLAID_RECORD_CANDIDATES_DIRECTORY"

	plaidSandboxHost = "sandbox.plaid.com"
	// plaidSays starts every line of the live process that reaches the terminal. Such a line holds no value of the run.
	plaidSays = "plaid-record: "

	sandboxBankID   = "ins_109508"
	sandboxBankName = "First Platypus Bank"

	signInLifetime = 30 * time.Minute
	sandboxPause   = 3 * time.Second
	sandboxPauses  = 60
	// sandboxRepeats is how often in a row Sandbox has to give the same changes.
	sandboxRepeats = 4
	// refreshAgain is how many answers without anything new pass before Sandbox is asked for new activity again.
	refreshAgain = 5
)

func init() {
	if directory := os.Getenv(plaidCandidatesVariable); directory != "" {
		plaidRecordings = os.DirFS(directory)
	}
}

// RecordPlaid records a scenario from Plaid Sandbox. The new recording replaces the tracked one only after it was scrubbed, searched
// for every live value of the run, and replayed without keys. What a failed scenario heard passes the same scrubbing and search, and
// its replay shows without a live value why it failed.
func RecordPlaid(t *testing.T, name string) {
	directory, err := os.MkdirTemp("", "mina-plaid-record-")
	if err != nil {
		t.Fatalf("create the private directory: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(directory, plaidRecordingsDirectory), 0o700); err != nil {
		t.Fatalf("create the private directory: %v", err)
	}
	candidateFile := filepath.Join(directory, plaidRecordingsDirectory, name+".json")
	live := exec.Command(os.Args[0], "-test.run=^TestPlaidLive$/^"+name+"$", "-test.count=1", "-test.timeout=45m")
	live.Env = append(os.Environ(), plaidLiveVariable+"="+directory)
	said := plaidLines{}
	liveErr := said.run(live)
	if _, err := os.Stat(candidateFile); err != nil {
		if err := os.RemoveAll(directory); err != nil {
			t.Errorf("remove the private directory: %v", err)
		}
		t.Fatalf("recording %s failed after %s, at %s", name, cmp.Or(said.last, "no request"), strings.Join(said.places, ", "))
	}

	replay := exec.Command(os.Args[0], "-test.run=^TestPlaidRecorded$/^"+name+"$", "-test.count=1", "-test.v")
	for _, variable := range os.Environ() {
		if !strings.HasPrefix(variable, "MINA_") {
			replay.Env = append(replay.Env, variable)
		}
	}
	replay.Env = append(replay.Env, plaidCandidatesVariable+"="+directory)
	output, err := replay.CombinedOutput()
	if liveErr != nil || err != nil || !bytes.Contains(output, []byte("--- PASS: TestPlaidRecorded/"+name)) {
		if err := os.WriteFile(filepath.Join(directory, "replay.log"), output, 0o600); err != nil {
			t.Errorf("keep the log of the replay: %v", err)
		}
		if liveErr != nil {
			t.Fatalf("recording %s failed at %s; its scrubbed answers and the log of their replay are in %s", name, strings.Join(said.places, ", "), directory)
		}
		t.Fatalf("the new recording of %s does not replay; it stays beside its log in %s", name, directory)
	}

	candidate, err := os.ReadFile(candidateFile)
	if err != nil {
		t.Fatalf("read the candidate: %v", err)
	}
	if err := os.WriteFile(filepath.Join("..", plaidRecordingsDirectory, name+".json"), candidate, 0o644); err != nil {
		t.Fatalf("replace the tracked recording: %v", err)
	}
	if err := os.RemoveAll(directory); err != nil {
		t.Errorf("remove the private directory: %v", err)
	}
}

// plaidLines reads what the live process prints. It passes on the recorder's own lines and keeps from the rest only where a test failed.
type plaidLines struct {
	last   string
	places []string
}

var testPlace = regexp.MustCompile(`\b\w+\.go:\d+\b`)

func (l *plaidLines) run(command *exec.Cmd) error {
	printed, writer := io.Pipe()
	command.Stdout, command.Stderr = writer, writer
	done := make(chan struct{})
	go func() {
		defer close(done)
		lines := bufio.NewReader(printed)
		for {
			line, err := lines.ReadString('\n')
			if said, isRecorder := strings.CutPrefix(line, plaidSays); isRecorder {
				l.last = strings.TrimSpace(said)
				fmt.Println(l.last)
			} else if place := testPlace.FindString(line); place != "" && !slices.Contains(l.places, place) {
				l.places = append(l.places, place)
			}
			if err != nil {
				return
			}
		}
	}()
	err := command.Run()
	_ = writer.Close()
	<-done

	return err
}

func sayPlaid(format string, args ...any) {
	fmt.Printf(plaidSays+format+"\n", args...)
}

// plaidRecorder answers the real provider from Plaid Sandbox and keeps what was said. The keys are in its memory only: Mina itself
// runs with the made-up ones, and the recorder replaces them on the wire.
type plaidRecorder struct {
	t         *testing.T
	directory string
	clientID  string
	secret    string
	note      plaidRecordingNote

	mu         sync.Mutex
	connection *PlaidConnection
	exchanges  []plaidExchange
	changes    [][]byte
	// aside is what the preparation and the pauses between requests said. The scrubber learns from it, and no recording holds it.
	aside []any
}

// LivePlaid starts a scenario against Plaid Sandbox in the process that RecordPlaid started for it, and leaves the candidate at its end.
func LivePlaid(t *testing.T, name string, setup PlaidSetup) *PlaidScenario {
	directory := os.Getenv(plaidLiveVariable)
	if directory == "" {
		t.Skip("only just plaid-record talks to Plaid Sandbox")
	}
	recorder := &plaidRecorder{
		t: t, directory: directory, clientID: takeEnvironment(appconfig.PlaidClientIDEnvironment), secret: takeEnvironment(appconfig.PlaidSecretEnvironment),
		note: plaidRecordingNote{Bank: sandboxBankName + ", " + sandboxBankID, TestUser: cmp.Or(setup.User, "user_good"), RecordedAt: time.Now().UTC().Truncate(time.Second)},
	}
	if recorder.clientID == "" || recorder.secret == "" {
		sayPlaid("the keys are not in the environment; run just --dotenv-path <keys file> plaid-record")
		t.FailNow()
	}
	t.Cleanup(func() {
		if len(recorder.exchanges) > 0 {
			recorder.leaveCandidate(name)
		}
	})
	scenario := &PlaidScenario{PlaidSource: recorder, Now: recorder.note.RecordedAt, signIn: recorder.signIn, addActivity: recorder.addActivity}
	if setup.User != "" {
		scenario.Connection = recorder.prepare(setup)
		recorder.connection = &scenario.Connection
	}

	return scenario
}

// takeEnvironment leaves the value in the recorder's memory only.
func takeEnvironment(name string) string {
	value := os.Getenv(name)
	_ = os.Unsetenv(name)
	return value
}

// ChangeAnswers returns every successful answer to a read of changes so far.
func (r *plaidRecorder) ChangeAnswers() [][]byte {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([][]byte(nil), r.changes...)
}

// RoundTrip sends the request to Plaid Sandbox and keeps it with its answer.
func (r *plaidRecorder) RoundTrip(request *http.Request) (*http.Response, error) {
	sent, err := io.ReadAll(request.Body)
	if err != nil {
		return nil, err
	}
	asked, err := decodePlaidJSON(sent)
	if err != nil {
		return nil, err
	}
	request.Body = io.NopCloser(bytes.NewReader(sent))
	response, err := (sandboxTransport{r}).RoundTrip(request)
	if err != nil {
		return nil, err
	}
	defer func() { _ = response.Body.Close() }()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}
	answered, err := decodePlaidJSON(body)
	if err != nil {
		return nil, errors.New("the answer is no JSON")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.note.SDK = request.UserAgent()
	r.exchanges = append(r.exchanges, plaidExchange{Path: request.URL.Path, Request: asked, Status: response.StatusCode, Answer: answered})
	if request.URL.Path == plaidChangesPath && response.StatusCode == http.StatusOK {
		r.changes = append(r.changes, body)
	}
	sayPlaid("request %d, %s", len(r.exchanges), request.URL.Path)

	return plaidResponse(request, response.StatusCode, body), nil
}

// sandboxTransport reaches Plaid Sandbox and nothing else. A client that follows a redirect comes through here again.
type sandboxTransport struct {
	recorder *plaidRecorder
}

func (s sandboxTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	if request.URL.Scheme != "https" || request.URL.Host != plaidSandboxHost {
		return nil, errors.New("record mode reaches Plaid Sandbox only")
	}
	live := request.Clone(request.Context())
	live.Header.Set("PLAID-CLIENT-ID", s.recorder.clientID)
	live.Header.Set("PLAID-SECRET", s.recorder.secret)

	return http.DefaultTransport.RoundTrip(live)
}

// call asks Sandbox beside the recording. A refusal ends the run and names only the step.
func (r *plaidRecorder) call(step string, path string, body map[string]any, answer any) {
	r.t.Helper()
	sent, err := json.Marshal(body)
	if err != nil {
		r.t.Fatal("encode a request")
	}
	request, err := http.NewRequestWithContext(r.t.Context(), http.MethodPost, "https://"+plaidSandboxHost+path, bytes.NewReader(sent))
	if err != nil {
		r.t.Fatal("make a request")
	}
	request.Header.Set("Content-Type", "application/json")
	client := http.Client{Transport: sandboxTransport{r}, Timeout: time.Minute}
	response, err := client.Do(request)
	if err != nil {
		sayPlaid("%s got no answer", step)
		r.t.FailNow()
	}
	defer func() { _ = response.Body.Close() }()
	received, err := io.ReadAll(response.Body)
	if err != nil || response.StatusCode != http.StatusOK {
		sayPlaid("%s was refused", step)
		r.t.FailNow()
	}
	said, err := decodePlaidJSON(received)
	if err != nil || json.Unmarshal(received, answer) != nil {
		sayPlaid("%s has an answer that cannot be read", step)
		r.t.FailNow()
	}
	r.mu.Lock()
	r.aside = append(r.aside, said)
	r.mu.Unlock()
}

// waitFor asks again until ready answers yes.
func (r *plaidRecorder) waitFor(step string, ready func() bool) {
	r.t.Helper()
	for range sandboxPauses {
		if ready() {
			return
		}
		time.Sleep(sandboxPause)
	}
	sayPlaid("%s took too long", step)
	r.t.FailNow()
}

type sandboxChanges struct {
	Status   string `json:"transactions_update_status"`
	Added    []any  `json:"added"`
	Modified []any  `json:"modified"`
	Removed  []any  `json:"removed"`
	Position string `json:"next_cursor"`
}

// waitForChanges asks for the changes since position until they are ready and Sandbox gave the same ones several times in a row. What
// it has just prepared can come and go for some seconds.
func (r *plaidRecorder) waitForChanges(step string, accessToken string, position any, ready func(sandboxChanges) bool) {
	r.t.Helper()
	request := map[string]any{"access_token": accessToken}
	if position != nil {
		request["cursor"] = position
	}
	var last sandboxChanges
	same := 0
	r.waitFor(step, func() bool {
		var changes sandboxChanges
		r.call("waiting for "+step, plaidChangesPath, request, &changes)
		switch {
		case !ready(changes):
			same = 0
		case same > 0 && reflect.DeepEqual(changes, last):
			same++
		default:
			same = 1
		}
		last = changes
		return same == sandboxRepeats
	})
}

// prepare makes the connection that a scenario starts from, with its history ready to be read.
func (r *plaidRecorder) prepare(setup PlaidSetup) PlaidConnection {
	r.t.Helper()
	var created struct {
		PublicToken string `json:"public_token"`
	}
	r.call("creating the test connection", "/sandbox/public_token/create", map[string]any{
		"institution_id": sandboxBankID, "initial_products": []string{"transactions"},
		"options": map[string]any{
			"override_username": setup.User, "override_password": "pass_good", "transactions": map[string]any{"days_requested": cmp.Or(setup.HistoryDays, 90)},
		},
	}, &created)
	var exchanged struct {
		AccessToken string `json:"access_token"`
		ItemID      string `json:"item_id"`
	}
	r.call("reading its token", "/item/public_token/exchange", map[string]any{"public_token": created.PublicToken}, &exchanged)
	r.t.Cleanup(func() { r.remove(exchanged.AccessToken) })

	r.waitForChanges("the history", exchanged.AccessToken, nil, func(changes sandboxChanges) bool {
		return changes.Status == "HISTORICAL_UPDATE_COMPLETE"
	})
	connection := PlaidConnection{
		Handle: "bank", AccessToken: exchanged.AccessToken, ItemID: exchanged.ItemID, InstitutionID: sandboxBankID, InstitutionName: sandboxBankName,
		Environment: "sandbox", BankAccounts: r.accounts(exchanged.AccessToken),
	}
	if setup.NeedsRepair {
		r.call("asking for a new sign-in", "/sandbox/item/reset_login", map[string]any{"access_token": exchanged.AccessToken}, &struct{}{})
	}

	return connection
}

// accounts lists the checking account and the credit card first, because the test bank books most of its transactions there.
func (r *plaidRecorder) accounts(accessToken string) []PlaidBankAccount {
	r.t.Helper()
	var listed struct {
		Accounts []struct {
			AccountID string `json:"account_id"`
			Name      string `json:"name"`
			Mask      string `json:"mask"`
			Type      string `json:"type"`
			Subtype   string `json:"subtype"`
		} `json:"accounts"`
	}
	r.call("reading its accounts", "/accounts/get", map[string]any{"access_token": accessToken}, &listed)
	rank := func(subtype string) int {
		return slices.Index([]string{"credit card", "checking"}, subtype)
	}
	slices.SortStableFunc(listed.Accounts, func(left, right struct {
		AccountID string `json:"account_id"`
		Name      string `json:"name"`
		Mask      string `json:"mask"`
		Type      string `json:"type"`
		Subtype   string `json:"subtype"`
	},
	) int {
		return cmp.Compare(rank(right.Subtype), rank(left.Subtype))
	})
	accounts := make([]PlaidBankAccount, 0, len(listed.Accounts))
	for index, account := range listed.Accounts {
		accounts = append(accounts, PlaidBankAccount{
			Handle: fmt.Sprintf("bank-account-%d", index+1), AccountID: account.AccountID, Name: account.Name, LastDigits: account.Mask,
			Type: account.Type, Subtype: account.Subtype, Mapping: map[string]any{},
		})
	}

	return accounts
}

// remove leaves nothing behind at Sandbox. A scenario that disconnected has done it already.
func (r *plaidRecorder) remove(accessToken string) {
	sent, err := json.Marshal(map[string]any{"access_token": accessToken})
	if err != nil {
		return
	}
	client := http.Client{Transport: sandboxTransport{r}, Timeout: time.Minute}
	if response, err := client.Post("https://"+plaidSandboxHost+"/item/remove", "application/json", bytes.NewReader(sent)); err == nil {
		_ = response.Body.Close()
	}
}

// addActivity has the changing test user go on: new transactions arrive, and pending ones post.
func (r *plaidRecorder) addActivity() {
	r.t.Helper()
	token := r.connection.AccessToken
	var position any
	for _, exchange := range r.exchanges {
		if answer, isObject := exchange.Answer.(map[string]any); isObject && exchange.Path == plaidChangesPath {
			position = answer["next_cursor"]
		}
	}
	refresh := func() {
		r.call("asking for new activity", "/transactions/refresh", map[string]any{"access_token": token}, &struct{}{})
	}
	refresh()
	waits := 0
	r.waitForChanges("new activity", token, position, func(changes sandboxChanges) bool {
		if len(changes.Added)+len(changes.Modified)+len(changes.Removed) > 0 {
			return true
		}
		// Sandbox answers some of these requests with nothing.
		if waits++; waits%refreshAgain == 0 {
			refresh()
		}
		return false
	})
}

// signIn hands the address to `just plaid-sign-in` through a private file and waits until the file is gone and Plaid has the result.
func (r *plaidRecorder) signIn(address string) {
	r.t.Helper()
	file := filepath.Join(r.directory, "sign-in-address")
	if err := os.WriteFile(file, []byte(address), 0o600); err != nil {
		r.t.Fatal("write the file for the sign-in address")
	}
	sayPlaid("complete the sign-in page now with: just plaid-sign-in %s", file)
	for deadline := time.Now().Add(signInLifetime); ; time.Sleep(time.Second) {
		if _, err := os.Stat(file); errors.Is(err, os.ErrNotExist) {
			break
		}
		if time.Now().After(deadline) {
			_ = os.Remove(file)
			sayPlaid("the sign-in page was not completed in time")
			r.t.FailNow()
		}
	}
	var linkToken any
	for _, exchange := range r.exchanges {
		if answer, isObject := exchange.Answer.(map[string]any); isObject && exchange.Path == "/link/token/create" {
			linkToken = answer["link_token"]
		}
	}
	r.waitFor("the result of the sign-in", func() bool {
		type visit struct {
			FinishedAt *string `json:"finished_at"`
		}
		var link struct {
			Visits []visit `json:"link_sessions"`
		}
		r.call("waiting for the result of the sign-in", "/link/token/get", map[string]any{"link_token": linkToken}, &link)
		return slices.ContainsFunc(link.Visits, func(v visit) bool { return v.FinishedAt != nil })
	})
}

// leaveCandidate writes the scrubbed recording once a search finds no live value in it.
func (r *plaidRecorder) leaveCandidate(name string) {
	r.t.Helper()
	scrubber := newPlaidScrubber()
	recording := map[string]any{"note": plain(r.note), "exchanges": plain(r.exchanges)}
	if r.connection != nil {
		recording["connection"] = plain(r.connection)
	}
	scrubber.learn("", recording["connection"])
	scrubber.learn("", recording["exchanges"])
	scrubber.learn("", r.aside)
	scrubbed := scrubber.scrub(recording)
	content := readablePlaidJSON(scrubbed)
	if left := scrubber.search(content, r.clientID, r.secret); left != "" {
		sayPlaid("the recording was not written, because it still holds %s", left)
		r.t.FailNow()
	}
	if err := os.WriteFile(filepath.Join(r.directory, plaidRecordingsDirectory, name+".json"), content, 0o600); err != nil {
		r.t.Fatal("write the candidate")
	}
	sayPlaid("scrubbed and searched, %d requests", len(r.exchanges))
}

// plain turns a value into maps, lists, texts, and numbers.
func plain(value any) any {
	encoded, err := json.Marshal(value)
	if err != nil {
		panic("encode a recording")
	}
	decoded, err := decodePlaidJSON(encoded)
	if err != nil {
		panic("decode a recording")
	}

	return decoded
}

// readablePlaidJSON is the repository's JSON style: sorted keys, two spaces, and ASCII only.
func readablePlaidJSON(value any) []byte {
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(value); err != nil {
		panic("encode a recording")
	}
	var ascii strings.Builder
	for _, char := range buffer.String() {
		switch {
		case char < 0x80:
			ascii.WriteRune(char)
		case char > 0xffff:
			high, low := (char-0x10000)>>10+0xd800, (char-0x10000)&0x3ff+0xdc00
			fmt.Fprintf(&ascii, `\u%04x\u%04x`, high, low)
		default:
			fmt.Fprintf(&ascii, `\u%04x`, char)
		}
	}

	return []byte(ascii.String())
}
