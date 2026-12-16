package httpapi

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/mishamsk/mina/internal/httpapi/openapi"
	"github.com/mishamsk/mina/internal/services/apiaudit"
	"github.com/mishamsk/mina/internal/services/initialization"
)

func (s *strictServer) GetInitialization(context.Context, openapi.GetInitializationRequestObject) (openapi.GetInitializationResponseObject, error) {
	return openapi.GetInitialization200JSONResponse{Initialized: initialization.Initialized()}, nil
}

func (s *strictServer) InitializeHousehold(context.Context, openapi.InitializeHouseholdRequestObject) (openapi.InitializeHouseholdResponseObject, error) {
	if err := initialization.Initialize(); err != nil {
		return nil, err
	}
	return openapi.InitializeHousehold200JSONResponse{Initialized: true}, nil
}

func requireInitialization(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if needsInitialization(r) && !initialization.Initialized() {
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
