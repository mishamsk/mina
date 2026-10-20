package httpapi

import (
	"context"

	"github.com/mishamsk/mina/internal/httpapi/openapi"
	"github.com/mishamsk/mina/internal/services/accountingconfig"
)

func (s *strictServer) ListAccountingConfig(ctx context.Context, _ openapi.ListAccountingConfigRequestObject) (openapi.ListAccountingConfigResponseObject, error) {
	records, err := s.deps.AccountingConfig.List(ctx)
	if err != nil {
		return nil, err
	}
	response := openapi.AccountingConfigListResponse{Sections: make([]openapi.AccountingConfigRecord, 0, len(records))}
	for _, record := range records {
		mapped, err := accountingConfigResponse(record)
		if err != nil {
			return nil, err
		}
		response.Sections = append(response.Sections, mapped)
	}
	return openapi.ListAccountingConfig200JSONResponse(response), nil
}

func (s *strictServer) GetAccountingConfig(ctx context.Context, request openapi.GetAccountingConfigRequestObject) (openapi.GetAccountingConfigResponseObject, error) {
	record, err := s.deps.AccountingConfig.Get(ctx, request.Section)
	if err != nil {
		return nil, err
	}
	mapped, err := accountingConfigResponse(record)
	if err != nil {
		return nil, err
	}
	return openapi.GetAccountingConfig200JSONResponse(mapped), nil
}

func (s *strictServer) ReplaceAccountingConfig(ctx context.Context, request openapi.ReplaceAccountingConfigRequestObject) (openapi.ReplaceAccountingConfigResponseObject, error) {
	record, err := s.deps.AccountingConfig.Replace(ctx, request.Section, request.Body.ExpectedRevision, request.Body.Value)
	if err != nil {
		return nil, err
	}
	mapped, err := accountingConfigResponse(record)
	if err != nil {
		return nil, err
	}
	return openapi.ReplaceAccountingConfig200JSONResponse(mapped), nil
}

func accountingConfigResponse(record accountingconfig.Record) (openapi.AccountingConfigRecord, error) {
	return openapi.AccountingConfigRecord{
		Section: record.Section, Label: record.Label, Value: record.Value, Revision: record.Revision,
	}, nil
}
