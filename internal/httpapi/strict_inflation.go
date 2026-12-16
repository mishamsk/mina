package httpapi

import (
	"context"
	"time"

	"github.com/mishamsk/mina/internal/httpapi/openapi"
	"github.com/mishamsk/mina/internal/services"
	"github.com/mishamsk/mina/internal/services/inflation"
	"github.com/mishamsk/mina/internal/services/values"
)

const monthLayout = "2006-01"

func (s *strictServer) ListInflationAreas(_ context.Context, _ openapi.ListInflationAreasRequestObject) (openapi.ListInflationAreasResponseObject, error) {
	areas := inflation.Areas()
	response := openapi.InflationAreaListResponse{Areas: make([]openapi.InflationArea, 0, len(areas))}
	for _, area := range areas {
		response.Areas = append(response.Areas, inflationAreaResponse(area))
	}
	return openapi.ListInflationAreas200JSONResponse(response), nil
}

func (s *strictServer) GetInflationIndex(ctx context.Context, request openapi.GetInflationIndexRequestObject) (openapi.GetInflationIndexResponseObject, error) {
	from, err := optionalMonthParam(request.Params.From, "from")
	if err != nil {
		return nil, err
	}
	to, err := optionalMonthParam(request.Params.To, "to")
	if err != nil {
		return nil, err
	}
	index, err := s.deps.Inflation.Index(ctx, inflation.MonthRange{From: from, To: to})
	if err != nil {
		return nil, err
	}
	response := openapi.InflationIndexResponse{
		Readiness: openapi.InflationIndexReadiness(index.Readiness),
		Months:    make([]openapi.InflationIndexMonth, 0, len(index.Months)),
	}
	if index.Choice.Configured() {
		source := openapi.InflationIndexChoiceSource(index.Choice.Source)
		area := index.Choice.Area
		response.Choice = openapi.InflationIndexChoice{Source: &source, Area: &area}
	}
	if index.Notice != "" {
		notice := index.Notice
		response.Notice = &notice
	}
	if index.Area != nil {
		area := inflationAreaResponse(*index.Area)
		response.Area = &area
		series := index.Series
		response.Series = &series
	}
	if index.Coverage != nil {
		first := monthLabel(index.Coverage.First)
		last := monthLabel(index.Coverage.Last)
		retrieved := index.Coverage.RetrievedAt
		response.First, response.Last, response.RetrievedAt = &first, &last, &retrieved
	}
	for _, month := range index.Months {
		response.Months = append(response.Months, openapi.InflationIndexMonth{
			Month: monthLabel(month.Month),
			Value: month.Value.String(),
			Kind:  openapi.InflationIndexMonthKind(month.Kind),
		})
	}
	return openapi.GetInflationIndex200JSONResponse(response), nil
}

func inflationAreaResponse(area inflation.Area) openapi.InflationArea {
	return openapi.InflationArea{Code: area.Code, Label: area.Label, Kind: openapi.InflationAreaKind(area.Kind)}
}

func optionalMonthParam(value *string, name string) (*values.CivilDate, error) {
	if value == nil {
		return nil, nil
	}
	parsed, err := time.Parse(monthLayout, *value)
	if err != nil {
		return nil, services.InvalidRequest(name + " must be a month in YYYY-MM form")
	}
	month := values.CivilDateFromTime(parsed)
	return &month, nil
}

func monthLabel(month values.CivilDate) string {
	return month.Time().Format(monthLayout)
}

func nullableMonthLabel(month *values.CivilDate) *string {
	if month == nil {
		return nil
	}
	return new(monthLabel(*month))
}
