package httpapi

import (
	"context"

	"github.com/mishamsk/mina/internal/httpapi/openapi"
)

func (s *strictServer) ListInflationAreas(_ context.Context, _ openapi.ListInflationAreasRequestObject) (openapi.ListInflationAreasResponseObject, error) {
	areas := s.deps.Inflation.Areas()
	response := openapi.InflationAreaListResponse{Areas: make([]openapi.InflationArea, 0, len(areas))}
	for _, area := range areas {
		response.Areas = append(response.Areas, openapi.InflationArea{
			Code:  area.Code,
			Label: area.Label,
			Kind:  openapi.InflationAreaKind(area.Kind),
		})
	}
	return openapi.ListInflationAreas200JSONResponse(response), nil
}
