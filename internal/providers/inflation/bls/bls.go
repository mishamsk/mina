package bls

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/mishamsk/mina/internal/services/inflation"
	loading "github.com/mishamsk/mina/internal/services/inflationloading"
	"github.com/mishamsk/mina/internal/services/values"
)

const (
	yearsWithoutKey       = 10
	yearsWithKey          = 20
	defaultRequestTimeout = 30 * time.Second
	maxResponseBytes      = 8 << 20
	statusSucceeded       = "REQUEST_SUCCEEDED"
	statusNotProcessed    = "REQUEST_NOT_PROCESSED"
	unavailableValue      = "-"
)

// yearShape and monthlyPeriod are the only year and monthly-period shapes BLS returns; Go's integer parsing alone
// would also accept signs and other forms.
var (
	yearShape     = regexp.MustCompile(`^[0-9]{4}$`)
	monthlyPeriod = regexp.MustCompile(`^M(0[1-9]|1[0-2])$`)
)

// noDataNotice is the BLS notice for a requested year without data: a normal answer, never an error.
var noDataNotice = regexp.MustCompile(`^No Data Available for Series (\S+) Year: ([0-9]{4})$`)

// Options controls the BLS client.
type Options struct {
	BaseURL string
	// RegistrationKey is optional; it raises the years-per-request limit and is sent only when set.
	RegistrationKey string
	HTTPClient      *http.Client
}

// Client reads monthly observations from the BLS Public Data API v2.
type Client struct {
	endpoint   string
	key        string
	httpClient *http.Client
}

var _ loading.Provider = (*Client)(nil)

// New creates a BLS client.
func New(opts Options) *Client {
	client := opts.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: defaultRequestTimeout}
	}
	return &Client{
		endpoint:   strings.TrimRight(opts.BaseURL, "/") + "/timeseries/data/",
		key:        opts.RegistrationKey,
		httpClient: client,
	}
}

// YearsPerRequest is the BLS limit: BLS truncates a longer range, adding only a notice, and still reports success.
func (c *Client) YearsPerRequest() int {
	if c.key != "" {
		return yearsWithKey
	}
	return yearsWithoutKey
}

type requestBody struct {
	SeriesID        []string `json:"seriesid"`
	StartYear       string   `json:"startyear"`
	EndYear         string   `json:"endyear"`
	RegistrationKey string   `json:"registrationkey,omitempty"`
}

type responseBody struct {
	Status  string   `json:"status"`
	Message []string `json:"message"`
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

// Observations returns the published monthly values of series for the inclusive year range.
func (c *Client) Observations(ctx context.Context, series string, startYear int, endYear int) ([]inflation.SeriesObservation, error) {
	body, err := json.Marshal(requestBody{
		SeriesID:        []string{series},
		StartYear:       strconv.Itoa(startYear),
		EndYear:         strconv.Itoa(endYear),
		RegistrationKey: c.key,
	})
	if err != nil {
		return nil, fmt.Errorf("%w: encode BLS request: %v", loading.ErrInvalidProviderConfig, err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("%w: build BLS request: %v", loading.ErrInvalidProviderConfig, err)
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := c.httpClient.Do(request)
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return nil, fmt.Errorf("%w: send BLS request: %v", loading.ErrProviderTimeout, err)
		}
		return nil, fmt.Errorf("%w: send BLS request: %v", loading.ErrProviderUnavailable, err)
	}
	defer func() { _ = response.Body.Close() }()
	data, err := io.ReadAll(io.LimitReader(response.Body, maxResponseBytes+1))
	if err != nil {
		return nil, fmt.Errorf("%w: read BLS response: %v", loading.ErrProviderUnavailable, err)
	}
	if len(data) > maxResponseBytes {
		return nil, fmt.Errorf("%w: BLS response exceeds %d bytes", loading.ErrMalformedProviderResponse, maxResponseBytes)
	}
	var decoded responseBody
	decodeErr := json.Unmarshal(data, &decoded)
	httpSuccess := response.StatusCode >= http.StatusOK && response.StatusCode < http.StatusMultipleChoices
	blsError := decodeErr == nil && decoded.Status != "" && decoded.Status != statusSucceeded
	switch {
	case !httpSuccess && blsError:
		return nil, c.rejection(decoded, statusError(response.StatusCode))
	case !httpSuccess:
		return nil, statusError(response.StatusCode)
	case decodeErr != nil:
		return nil, fmt.Errorf("%w: decode BLS response: %v", loading.ErrMalformedProviderResponse, decodeErr)
	case decoded.Status == "":
		return nil, fmt.Errorf("%w: BLS response has no status", loading.ErrMalformedProviderResponse)
	case blsError:
		return nil, c.rejection(decoded, loading.ErrProviderRejected)
	}
	return c.completeAnswer(decoded, series, startYear, endYear)
}

// completeAnswer accepts a successful answer only when it answers exactly what was asked: the requested series alone,
// rows only inside the requested years, and every requested year either with rows or with the "No Data Available"
// notice. Any other notice, including the one BLS adds when it truncates a range, fails the request.
func (c *Client) completeAnswer(decoded responseBody, series string, startYear int, endYear int) ([]inflation.SeriesObservation, error) {
	if len(decoded.Results.Series) != 1 || decoded.Results.Series[0].SeriesID != series {
		returned := make([]string, 0, len(decoded.Results.Series))
		for _, answer := range decoded.Results.Series {
			returned = append(returned, answer.SeriesID)
		}
		return nil, fmt.Errorf("%w: BLS answered for series %v, want only %s", loading.ErrMalformedProviderResponse, returned, series)
	}
	answered := make(map[int]bool, endYear-startYear+1)
	for _, message := range decoded.Message {
		match := noDataNotice.FindStringSubmatch(message)
		year := 0
		if match != nil {
			year, _ = strconv.Atoi(match[2])
		}
		if match == nil || match[1] != series || year < startYear || year > endYear {
			return nil, fmt.Errorf("%w: unexpected BLS notice %q", loading.ErrMalformedProviderResponse, c.redact(message))
		}
		answered[year] = true
	}
	observations := []inflation.SeriesObservation{}
	for _, row := range decoded.Results.Series[0].Data {
		year, err := strconv.Atoi(row.Year)
		if !yearShape.MatchString(row.Year) || err != nil || year < startYear || year > endYear {
			return nil, fmt.Errorf("%w: BLS year %q outside the requested %d-%d", loading.ErrMalformedProviderResponse, row.Year, startYear, endYear)
		}
		answered[year] = true
		observation, ok, err := monthlyObservation(series, year, row.Period, row.Value)
		if err != nil {
			return nil, err
		}
		if ok {
			observations = append(observations, observation)
		}
	}
	for year := startYear; year <= endYear; year++ {
		if !answered[year] {
			return nil, fmt.Errorf("%w: BLS answer has neither data nor a no-data notice for %d", loading.ErrMalformedProviderResponse, year)
		}
	}
	return observations, nil
}

func (c *Client) redact(message string) string {
	if c.key == "" {
		return message
	}
	return strings.ReplaceAll(message, c.key, "[registration key]")
}

// monthlyObservation keeps periods M01-M12 with a published value; annual M13, semiannual S01-S03, and "-" rows are
// not observations, and any other period is malformed.
func monthlyObservation(series string, year int, period string, value string) (inflation.SeriesObservation, bool, error) {
	switch period {
	case "M13", "S01", "S02", "S03":
		return inflation.SeriesObservation{}, false, nil
	}
	if !monthlyPeriod.MatchString(period) {
		return inflation.SeriesObservation{}, false, fmt.Errorf("%w: BLS period %q", loading.ErrMalformedProviderResponse, period)
	}
	month, _ := strconv.Atoi(period[1:])
	if value == unavailableValue {
		return inflation.SeriesObservation{}, false, nil
	}
	parsed, err := values.ParseDecimal(value)
	if err != nil {
		return inflation.SeriesObservation{}, false, fmt.Errorf("%w: BLS value %q for %d %s: %v", loading.ErrMalformedProviderResponse, value, year, period, err)
	}
	return inflation.SeriesObservation{
		Series: series,
		Month:  values.CivilDateFromTime(time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)),
		Value:  parsed,
	}, true, nil
}

// rejection refines the classification of a BLS error body. The HTTP outcome decides whether a load may retry;
// the body changes that only to report a spent quota, which never retries, and names a rejected key only where the
// HTTP outcome was already a permanent rejection.
func (c *Client) rejection(decoded responseBody, base error) error {
	message := c.redact(strings.Join(decoded.Message, "; "))
	lower := strings.ToLower(message)
	switch {
	case decoded.Status == statusNotProcessed && strings.Contains(lower, "threshold"):
		return fmt.Errorf("%w: BLS %s: %s", loading.ErrQuotaExhausted, decoded.Status, message)
	case errors.Is(base, loading.ErrProviderRejected) && strings.Contains(lower, "key"):
		return fmt.Errorf("%w: BLS %s: %s", loading.ErrProviderAuth, decoded.Status, message)
	default:
		return fmt.Errorf("%w: BLS %s: %s", base, decoded.Status, message)
	}
}

func statusError(status int) error {
	switch {
	case status == http.StatusUnauthorized || status == http.StatusForbidden:
		return fmt.Errorf("%w: BLS returned HTTP %d", loading.ErrProviderAuth, status)
	case status == http.StatusTooManyRequests:
		return fmt.Errorf("%w: BLS returned HTTP %d", loading.ErrQuotaExhausted, status)
	case status >= http.StatusInternalServerError || status == http.StatusRequestTimeout:
		return fmt.Errorf("%w: BLS returned HTTP %d", loading.ErrProviderUnavailable, status)
	default:
		return fmt.Errorf("%w: BLS returned HTTP %d", loading.ErrProviderRejected, status)
	}
}
