package apptest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
)

// BLSRequest is one request the app sent to the BLS Public Data API.
type BLSRequest struct {
	Method          string
	Path            string
	SeriesIDs       []string
	StartYear       int
	EndYear         int
	RegistrationKey string
}

// FakeBLS serves test-owned or recorded BLS Public Data API v2 answers through an injected HTTP transport.
// Like BLS, a successful answer lists only the requested years, newest first, and reports years without data in its messages.
type FakeBLS struct {
	mu       sync.Mutex
	rows     map[string]map[int][]blsRow
	requests []BLSRequest
	scripted []func() (*http.Response, error)
}

type blsRow struct {
	period string
	value  string
}

// NewFakeBLS returns a BLS fake with no data.
func NewFakeBLS() *FakeBLS {
	return &FakeBLS{rows: map[string]map[int][]blsRow{}}
}

// WithFakeBLS routes every BLS request of the real provider to fake.
func WithFakeBLS(fake *FakeBLS) Option {
	return func(opts *clientOptions) {
		opts.runtimeOptions.Dependencies.InflationHTTPClient = &http.Client{Transport: fake}
	}
}

// WithBLSRegistrationKey supplies the BLS registration key through the test app's process environment.
func WithBLSRegistrationKey(key string) Option {
	return func(opts *clientOptions) {
		opts.blsRegistrationKey = &key
	}
}

// Set publishes one monthly value; month is YYYY-MM and value may be "-" for a month BLS lists as unavailable.
func (f *FakeBLS) Set(series string, month string, value string) {
	year, err := strconv.Atoi(month[:4])
	if err != nil || len(month) != 7 {
		panic(fmt.Sprintf("fake BLS month %q must be YYYY-MM", month))
	}
	f.SetPeriod(series, year, "M"+month[5:], value)
}

// SetPeriod publishes or republishes one row for any BLS period, including annual M13 and semiannual S01-S03 rows.
func (f *FakeBLS) SetPeriod(series string, year int, period string, value string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.rows[series] == nil {
		f.rows[series] = map[int][]blsRow{}
	}
	for index, row := range f.rows[series][year] {
		if row.period == period {
			f.rows[series][year][index].value = value
			return
		}
	}
	f.rows[series][year] = append(f.rows[series][year], blsRow{period: period, value: value})
}

// LoadRecorded publishes every series row of a recorded BLS response file.
func (f *FakeBLS) LoadRecorded(t testing.TB, path string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read recorded BLS response: %v", err)
	}
	var recorded struct {
		Results struct {
			Series []struct {
				SeriesID string `json:"seriesID"`
				Data     []struct {
					Year   string `json:"year"`
					Period string `json:"period"`
					Value  string `json:"value"`
				} `json:"data"`
			} `json:"series"`
		} `json:"Results"`
	}
	if err := json.Unmarshal(data, &recorded); err != nil {
		t.Fatalf("decode recorded BLS response: %v", err)
	}
	for _, series := range recorded.Results.Series {
		for _, row := range series.Data {
			year, err := strconv.Atoi(row.Year)
			if err != nil {
				t.Fatalf("recorded BLS year %q: %v", row.Year, err)
			}
			f.SetPeriod(series.SeriesID, year, row.Period, row.Value)
		}
	}
}

// RespondNext makes the next request answer with an HTTP status and raw body instead of data.
func (f *FakeBLS) RespondNext(status int, body string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.scripted = append(f.scripted, func() (*http.Response, error) {
		return &http.Response{
			StatusCode: status,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(strings.NewReader(body)),
		}, nil
	})
}

// RejectNext makes the next request answer HTTP 200 with a non-success BLS status and messages.
func (f *FakeBLS) RejectNext(status string, messages ...string) {
	encoded, _ := json.Marshal(map[string]any{"status": status, "responseTime": 1, "message": messages, "Results": map[string]any{}})
	f.RespondNext(http.StatusOK, string(encoded))
}

// AnswerNext lets the next request receive its ordinary answer so a later scripted response applies to a later request.
func (f *FakeBLS) AnswerNext() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.scripted = append(f.scripted, nil)
}

// FailNext makes the next request fail at the transport, as an unreachable host does.
func (f *FakeBLS) FailNext(message string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.scripted = append(f.scripted, func() (*http.Response, error) {
		return nil, fmt.Errorf("%s", message)
	})
}

// Requests returns every request received so far.
func (f *FakeBLS) Requests() []BLSRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]BLSRequest(nil), f.requests...)
}

// RoundTrip records the request and answers it like the BLS Public Data API.
func (f *FakeBLS) RoundTrip(request *http.Request) (*http.Response, error) {
	var body struct {
		SeriesID        []string `json:"seriesid"`
		StartYear       string   `json:"startyear"`
		EndYear         string   `json:"endyear"`
		RegistrationKey string   `json:"registrationkey"`
	}
	if request.Body != nil {
		data, err := io.ReadAll(request.Body)
		if err != nil {
			return nil, err
		}
		_ = json.Unmarshal(data, &body)
	}
	startYear, _ := strconv.Atoi(body.StartYear)
	endYear, _ := strconv.Atoi(body.EndYear)
	f.mu.Lock()
	f.requests = append(f.requests, BLSRequest{
		Method: request.Method, Path: request.URL.Path, SeriesIDs: body.SeriesID,
		StartYear: startYear, EndYear: endYear, RegistrationKey: body.RegistrationKey,
	})
	var failure func() (*http.Response, error)
	if len(f.scripted) > 0 {
		failure = f.scripted[0]
		f.scripted = f.scripted[1:]
	}
	f.mu.Unlock()
	if failure != nil {
		return failure()
	}
	return f.answer(body.SeriesID, startYear, endYear), nil
}

func (f *FakeBLS) answer(seriesIDs []string, startYear int, endYear int) *http.Response {
	f.mu.Lock()
	defer f.mu.Unlock()
	messages := []string{}
	series := []map[string]any{}
	for _, seriesID := range seriesIDs {
		data := []map[string]any{}
		for year := endYear; year >= startYear; year-- {
			rows := append([]blsRow(nil), f.rows[seriesID][year]...)
			if len(rows) == 0 {
				messages = append(messages, fmt.Sprintf("No Data Available for Series %s Year: %d", seriesID, year))
				continue
			}
			sort.SliceStable(rows, func(i, j int) bool { return rows[i].period > rows[j].period })
			for _, row := range rows {
				data = append(data, map[string]any{"year": strconv.Itoa(year), "period": row.period, "value": row.value, "footnotes": []map[string]any{{}}})
			}
		}
		series = append(series, map[string]any{"seriesID": seriesID, "data": data})
	}
	encoded, _ := json.Marshal(map[string]any{
		"status": "REQUEST_SUCCEEDED", "responseTime": 1, "message": messages,
		"Results": map[string]any{"series": series},
	})
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(bytes.NewReader(encoded)),
	}
}

// unexpectedBLSTransport fails any BLS request from a test that did not install a fake, so no test reaches BLS.
type unexpectedBLSTransport struct {
	t testing.TB
}

func (u unexpectedBLSTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	u.t.Errorf("unexpected BLS request to %s; install apptest.WithFakeBLS", request.URL)
	return nil, fmt.Errorf("unexpected BLS request")
}
