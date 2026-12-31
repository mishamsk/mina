package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/mishamsk/mina/internal/httpapi/openapi"
	"github.com/mishamsk/mina/internal/services/pages"
	"github.com/mishamsk/mina/internal/services/transactions"
	"github.com/mishamsk/mina/internal/services/values"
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
	return openapi.PageRecord{
		Definition: definition,
		Version:    pageVersion(record.Version),
		Source:     openapi.PageSource(record.Source),
		Notices:    notices,
		Reads:      openapi.PageReads(record.Reads),
	}, nil
}

func pageVersion(version pages.Version) *openapi.PageVersion {
	if version == "" {
		return nil
	}
	return new(openapi.PageVersion(version))
}

func (s *strictServer) PreviewSQLWidget(ctx context.Context, r openapi.PreviewSQLWidgetRequestObject) (openapi.PreviewSQLWidgetResponseObject, error) {
	preview := pages.SQLPreview{SQLConfig: pages.SQLConfig{Query: r.Body.Query, Display: string(r.Body.Display)}}
	if r.Body.Formats != nil {
		preview.Formats = make(map[string]pages.Format, len(*r.Body.Formats))
		for column, format := range *r.Body.Formats {
			preview.Formats[column] = pages.Format(format)
		}
	}
	preview.Chart = chartSettings(r.Body.Chart)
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
	result, err := s.deps.Pages.SQLData(ctx, r.PageId, r.WidgetId, pageInputs(r.Params.Input))
	if err != nil {
		return nil, err
	}
	return openapi.GetSQLWidgetData200JSONResponse(sqlResponse(result)), nil
}

func (s *strictServer) GetWidgetFigures(ctx context.Context, r openapi.GetWidgetFiguresRequestObject) (openapi.GetWidgetFiguresResponseObject, error) {
	read, err := s.deps.Pages.WidgetFigures(ctx, r.PageId, r.WidgetId, pageInputs(r.Params.Input))
	if err != nil {
		return nil, err
	}
	response := openapi.WidgetFigures{
		Version: pageVersion(read.Version), Today: openAPIDate(read.Today), TodayEndsAt: read.TodayEndsAt.UTC(),
		Figures: make([]openapi.WidgetFigure, len(read.Figures)), Failures: make([]openapi.WidgetFailure, len(read.Failures)),
	}
	for index, figure := range read.Figures {
		written := openapi.WidgetFigure{Text: figure.Text, Type: openapi.WidgetFigureType(figure.Type), State: openapi.WidgetFigureState(figure.State)}
		if figure.Format != "" {
			written.Format = new(openapi.FigureFormat(figure.Format))
		}
		if figure.Value != nil {
			written.Value = new(sqlCell(figure.Value))
		}
		if figure.Variable != "" {
			written.Variable = &figure.Variable
		}
		response.Figures[index] = written
	}
	if read.Measure != nil {
		response.Measure = new(widgetMeasure(*read.Measure))
	}
	for index, failure := range read.Failures {
		response.Failures[index] = openapi.WidgetFailure{Variable: failure.Variable, Label: failure.Label, Message: failure.Message}
	}
	return openapi.GetWidgetFigures200JSONResponse(response), nil
}

func widgetMeasure(measure pages.MeasureFigures) openapi.WidgetMeasure {
	written := openapi.WidgetMeasure{
		Measure: openapi.PageMeasure(measure.Measure), Counts: openapi.WidgetMeasureCounts(measure.Counts),
		State: openapi.WidgetMeasureState(measure.State), ChangePercent: nullableDecimalString(measure.ChangePercent),
	}
	if window := measure.Window; window != nil {
		written.From, written.To = new(openAPIDate(window.From)), new(openAPIDate(window.To))
		written.Matched, written.Unconverted, written.Value = &window.Matched, &window.Unconverted, nullableDecimalString(window.Value)
	}
	if baseline := measure.Baseline; baseline != nil {
		written.Baseline = &openapi.WidgetMeasureBaseline{
			From: openAPIDate(baseline.From), To: openAPIDate(baseline.To), Matched: baseline.Matched, Value: nullableDecimalString(baseline.Value),
		}
	}
	return written
}

func pageInputs(given *openapi.PageInput) []string {
	if given == nil {
		return nil
	}
	return *given
}

// pageRead is the page another read takes names from, empty for none.
func pageRead(id *string, inputs *openapi.PageInput) transactions.PageRead {
	page := transactions.PageRead{Inputs: pageInputs(inputs)}
	if id != nil {
		page.ID = *id
	}
	return page
}

func chartSettings(chart *openapi.SQLWidgetChart) *pages.ChartSettings {
	if chart == nil {
		return nil
	}
	settings := &pages.ChartSettings{
		Stack:  chart.Stack != nil && *chart.Stack,
		Shares: chart.Shares != nil && *chart.Shares,
		ScatterColumns: pages.ScatterColumns{
			X: optionalStringParam(chart.X), Y: optionalStringParam(chart.Y), Size: optionalStringParam(chart.Size),
			Series: optionalStringParam(chart.Series), Name: optionalStringParam(chart.Name),
		},
	}
	if chart.Orientation != nil {
		settings.Orientation = string(*chart.Orientation)
	}
	if chart.Light != nil {
		settings.Light = *chart.Light
	}
	if chart.Lines != nil {
		settings.Lines = *chart.Lines
	}
	return settings
}

func chartFigures(chart *pages.ChartFigures) *openapi.SQLWidgetChartFigures {
	if chart == nil {
		return nil
	}
	figures := &openapi.SQLWidgetChartFigures{Total: nullableDecimalString(chart.Total)}
	if chart.Totals != nil {
		figures.Totals = new(decimalStrings(chart.Totals))
	}
	if chart.Shares != nil {
		shares := make([][]*string, len(chart.Shares))
		for index, row := range chart.Shares {
			shares[index] = decimalStrings(row)
		}
		figures.Shares = &shares
	}
	return figures
}

func decimalStrings(amounts []*values.Decimal) []*string {
	written := make([]*string, len(amounts))
	for index, amount := range amounts {
		written[index] = nullableDecimalString(amount)
	}
	return written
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
		Chart:   chartFigures(result.Chart),
		Version: pageVersion(result.Version), Today: openAPIDate(result.Today), TodayEndsAt: result.TodayEndsAt.UTC(),
	}
}
