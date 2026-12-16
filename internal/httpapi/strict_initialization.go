package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/mishamsk/mina/internal/httpapi/openapi"
	"github.com/mishamsk/mina/internal/services/apiaudit"
	"github.com/mishamsk/mina/internal/services/initialization"
)

func (s *strictServer) GetInitialization(context.Context, openapi.GetInitializationRequestObject) (openapi.GetInitializationResponseObject, error) {
	return openapi.GetInitialization200JSONResponse(s.initializationStatus()), nil
}

func (s *strictServer) InitializeHousehold(ctx context.Context, req openapi.InitializeHouseholdRequestObject) (openapi.InitializeHouseholdResponseObject, error) {
	if err := s.deps.Initialization.Initialize(ctx, initializationCodes(*req.Body)); err != nil {
		return nil, err
	}
	return openapi.InitializeHousehold200JSONResponse(s.initializationStatus()), nil
}

func initializationCodes(body openapi.InitializationRequest) initialization.Codes {
	c := initialization.Defaults()
	if body.BaseCurrency != nil {
		c.BaseCurrency = *body.BaseCurrency
	}
	if body.InflationCountry != nil {
		c.InflationCountry = *body.InflationCountry
	}
	return c
}

// ValidateInitialization checks startup input against the REST schema and setup
// rules before a demo can create its database.
func ValidateInitialization(input string) (initialization.Codes, error) {
	var document any
	var body openapi.InitializationRequest
	if len(input) > maxAPIRequestBodyBytes || json.Unmarshal([]byte(input), &document) != nil ||
		mustOpenAPIValidationSpec().Components.Schemas["InitializationRequest"].Value.VisitJSON(document) != nil ||
		json.Unmarshal([]byte(input), &body) != nil {
		return initialization.Codes{}, errors.New("invalid demo initialization JSON")
	}
	codes := initializationCodes(body)
	return codes, codes.Validate()
}

func (s *strictServer) initializationStatus() openapi.InitializationStatus {
	c := s.deps.Initialization.Status()
	if c.BaseCurrency == "" {
		return openapi.InitializationStatus{}
	}
	return openapi.InitializationStatus{Initialized: true, BaseCurrency: &c.BaseCurrency, InflationCountry: &c.InflationCountry}
}

func requireInitialization(setup *initialization.Service, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if needsInitialization(r) && setup.BaseCurrency() == "" {
			WriteAPIError(w, http.StatusConflict, openapi.APIErrorCodeInitializationRequired, "household initialization required")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func needsInitialization(r *http.Request) bool {
	switch r.URL.Path {
	case "/api/auth/status", "/api/auth/login", "/api/auth/logout", "/api/initialization":
		return false
	case "/api/health":
		surface, _ := requestClientSurface(r)
		return surface == apiaudit.ClientSurfaceCLI || surface == apiaudit.ClientSurfaceMCP
	default:
		return true
	}
}

// SubmitInitialization dispatches startup JSON through the trusted REST tree.
func SubmitInitialization(ctx context.Context, trusted http.Handler, input string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "/api/initialization", strings.NewReader(input))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	response := newBufferedResponseWriter()
	trusted.ServeHTTP(response, req)
	if response.status != http.StatusOK {
		return fmt.Errorf("household initialization failed (HTTP %d): %s", response.status, strings.TrimSpace(response.body.String()))
	}
	return nil
}
