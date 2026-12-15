package httpapi

import (
	"context"
	"encoding/json"

	"github.com/mishamsk/mina/internal/httpapi/openapi"
	"github.com/mishamsk/mina/internal/services/pages"
)

func (s *strictServer) ListPages(ctx context.Context, _ openapi.ListPagesRequestObject) (openapi.ListPagesResponseObject, error) {
	summaries, err := s.deps.Pages.List(ctx)
	if err != nil {
		return nil, err
	}
	response := openapi.PageListResponse{Pages: make([]openapi.PageSummary, 0, len(summaries))}
	for _, summary := range summaries {
		response.Pages = append(response.Pages, openapi.PageSummary{Id: summary.ID, Title: summary.Title, Source: openapi.PageSource(summary.Source)})
	}
	return openapi.ListPages200JSONResponse(response), nil
}

func (s *strictServer) GetPage(ctx context.Context, request openapi.GetPageRequestObject) (openapi.GetPageResponseObject, error) {
	defaultView := request.Params.View != nil && *request.Params.View == openapi.PageViewModeDefault
	record, err := s.deps.Pages.Get(ctx, request.PageId, defaultView)
	if err != nil {
		return nil, err
	}
	response, err := pageRecordResponse(record)
	if err != nil {
		return nil, err
	}
	return openapi.GetPage200JSONResponse(response), nil
}

func (s *strictServer) PutPage(ctx context.Context, request openapi.PutPageRequestObject) (openapi.PutPageResponseObject, error) {
	record, err := s.deps.Pages.Put(ctx, request.PageId, *request.Body)
	if err != nil {
		return nil, err
	}
	response, err := pageRecordResponse(record)
	if err != nil {
		return nil, err
	}
	return openapi.PutPage200JSONResponse(response), nil
}

func (s *strictServer) DeletePage(ctx context.Context, request openapi.DeletePageRequestObject) (openapi.DeletePageResponseObject, error) {
	if err := s.deps.Pages.Delete(ctx, request.PageId); err != nil {
		return nil, err
	}
	return openapi.DeletePage204Response{}, nil
}

func pageRecordResponse(record pages.Record) (openapi.PageRecord, error) {
	definition, err := json.Marshal(record.Definition)
	if err != nil {
		return openapi.PageRecord{}, err
	}
	notices := make([]openapi.PageNotice, 0, len(record.Notices))
	for _, notice := range record.Notices {
		notices = append(notices, openapi.PageNotice{WidgetId: notice.WidgetID, Field: notice.Field, Message: notice.Message})
	}
	return openapi.PageRecord{Definition: definition, Source: openapi.PageSource(record.Source), Notices: notices}, nil
}
