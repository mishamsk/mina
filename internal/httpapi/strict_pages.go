package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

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
	record, err := s.deps.Shell.PutPage(ctx, request.PageId, *request.Body)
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
	if err := s.deps.Shell.DeletePage(ctx, request.PageId); err != nil {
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
		notices = append(notices, openapi.PageNotice{WidgetId: notice.WidgetID, Field: notice.Field, Message: notice.Message, Reference: notice.Reference})
	}
	return openapi.PageRecord{Definition: definition, Source: openapi.PageSource(record.Source), Notices: notices}, nil
}

func (s *strictServer) PreviewSQLWidget(ctx context.Context, r openapi.PreviewSQLWidgetRequestObject) (openapi.PreviewSQLWidgetResponseObject, error) {
	preview := pages.SQLPreview{SQLConfig: pages.SQLConfig{Query: r.Body.Query, Display: string(r.Body.Display)}}
	if r.Body.Formats != nil {
		preview.Formats = make(map[string]pages.Format, len(*r.Body.Formats))
		for column, format := range *r.Body.Formats {
			preview.Formats[column] = pages.Format(format)
		}
	}
	if r.Body.Variables != nil {
		preview.Variables = *r.Body.Variables
	}
	if r.Body.Inputs != nil {
		preview.Inputs = *r.Body.Inputs
	}
	result, err := s.deps.Pages.PreviewSQL(ctx, preview)
	if err != nil {
		return nil, err
	}
	return openapi.PreviewSQLWidget200JSONResponse(sqlResponse(result)), nil
}

func (s *strictServer) GetSQLWidgetData(ctx context.Context, r openapi.GetSQLWidgetDataRequestObject) (openapi.GetSQLWidgetDataResponseObject, error) {
	var inputs []string
	if r.Params.Input != nil {
		inputs = *r.Params.Input
	}
	result, err := s.deps.Pages.SQLData(ctx, r.PageId, r.WidgetId, inputs)
	if err != nil {
		return nil, err
	}
	return openapi.GetSQLWidgetData200JSONResponse(sqlResponse(result)), nil
}

func sqlCell(value any) string {
	if instant, ok := value.(time.Time); ok {
		return instant.Format(time.RFC3339Nano)
	}
	return fmt.Sprint(value)
}

func sqlResponse(result pages.SQLResult) openapi.SQLWidgetResult {
	cols := make([]openapi.SQLWidgetColumn, len(result.Columns))
	for i, c := range result.Columns {
		cols[i] = openapi.SQLWidgetColumn{Name: c.Name, Type: openapi.SQLWidgetColumnType(c.Type)}
	}
	rows := make([][]*string, len(result.Rows))
	for i, row := range result.Rows {
		rows[i] = make([]*string, len(row))
		for j, cell := range row {
			if cell != nil {
				rows[i][j] = new(sqlCell(cell))
			}
		}
	}
	return openapi.SQLWidgetResult{
		Display: result.Display, Columns: cols, Rows: rows,
		Today: openAPIDate(result.Today), TodayEndsAt: result.TodayEndsAt.UTC(),
	}
}
