package httpapi

import (
	"context"

	"github.com/mishamsk/mina/internal/httpapi/openapi"
	"github.com/mishamsk/mina/internal/services/householdconfig"
)

func (s *strictServer) ListHouseholdConfig(ctx context.Context, _ openapi.ListHouseholdConfigRequestObject) (openapi.ListHouseholdConfigResponseObject, error) {
	records, err := s.deps.HouseholdConfig.List(ctx)
	if err != nil {
		return nil, err
	}
	response := openapi.HouseholdConfigListResponse{Sections: make([]openapi.HouseholdConfigRecord, 0, len(records))}
	for _, record := range records {
		response.Sections = append(response.Sections, householdConfigResponse(record))
	}
	return openapi.ListHouseholdConfig200JSONResponse(response), nil
}

func (s *strictServer) GetHouseholdConfig(ctx context.Context, request openapi.GetHouseholdConfigRequestObject) (openapi.GetHouseholdConfigResponseObject, error) {
	record, err := s.deps.HouseholdConfig.Get(ctx, request.Section)
	if err != nil {
		return nil, err
	}
	return openapi.GetHouseholdConfig200JSONResponse(householdConfigResponse(record)), nil
}

func (s *strictServer) ReplaceHouseholdConfig(ctx context.Context, request openapi.ReplaceHouseholdConfigRequestObject) (openapi.ReplaceHouseholdConfigResponseObject, error) {
	record, err := s.deps.HouseholdConfig.Replace(ctx, request.Section, request.Body.ExpectedRevision, request.Body.Value)
	if err != nil {
		return nil, err
	}
	return openapi.ReplaceHouseholdConfig200JSONResponse(householdConfigResponse(record)), nil
}

func householdConfigResponse(record householdconfig.Record) openapi.HouseholdConfigRecord {
	return openapi.HouseholdConfigRecord{
		Section: record.Section, Label: record.Label, Value: record.Value, Revision: record.Revision,
	}
}
