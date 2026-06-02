package serpsu25

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// CircleChartResponse is the snapshot distribution chart for one search-param
// combination: the share of phrases (percent, 0-100) falling into each position
// bucket at a single completed sub-check. Top1_5 is computed live from positions;
// every other bucket comes from stored chart points (a missing point reads as 0).
type CircleChartResponse struct {
	Top1_3       float64 `json:"top1_3"`
	Top1_5       float64 `json:"top1_5"`
	Top1_10      float64 `json:"top1_10"`
	Top11_30     float64 `json:"top11_30"`
	Top31_50     float64 `json:"top31_50"`
	Top51_100    float64 `json:"top51_100"`
	TopBeyond100 float64 `json:"topBeyond100"`
}

// ChartSeriesPoint is one point of a chart time-series: the metric Value at the
// moment its sub-check finished. The meaning of Value depends on the chart
// (percent, absolute phrase count, visibility, or average position).
type ChartSeriesPoint struct {
	Date  time.Time `json:"date"`
	Value float64   `json:"value"`
}

// TopBucketsChartResponse is a time-series chart split into the six position
// buckets, returned by both TopPercent and TopAbs. In TopPercent each point's
// Value is a percent (share of phrases); in TopAbs it is an absolute phrase
// count. Each series is empty (not nil) when there is no data in the period.
type TopBucketsChartResponse struct {
	Top1_3       []ChartSeriesPoint `json:"top1_3"`
	Top1_10      []ChartSeriesPoint `json:"top1_10"`
	Top11_30     []ChartSeriesPoint `json:"top11_30"`
	Top31_50     []ChartSeriesPoint `json:"top31_50"`
	Top51_100    []ChartSeriesPoint `json:"top51_100"`
	TopBeyond100 []ChartSeriesPoint `json:"topBeyond100"`
}

// SeriesChartResponse is a single time-series chart, returned by Visibility
// (Value = visibility metric 0-100, higher is better) and AvgPositions (Value =
// average position, lower is better). Series is sorted by date ascending and is
// empty (not nil) when there is no data in the period.
type SeriesChartResponse struct {
	Series []ChartSeriesPoint `json:"series"`
}

// ChartQuery selects the data for a time-series chart: ParamID is the required
// search-param combination GUID and DateFrom/DateTo bound the period. Both dates
// are optional; when set they are sent as RFC3339 query params (dateFrom is
// normalized server-side to the start of day, dateTo to the end of day).
type ChartQuery struct {
	ParamID  string
	DateFrom *time.Time
	DateTo   *time.Time
}

func (p ChartQuery) values() url.Values {
	q := url.Values{}
	q.Set("paramId", p.ParamID)
	if p.DateFrom != nil {
		q.Set("dateFrom", p.DateFrom.Format(time.RFC3339))
	}
	if p.DateTo != nil {
		q.Set("dateTo", p.DateTo.Format(time.RFC3339))
	}
	return q
}

// Circle returns the snapshot position-bucket distribution for a single completed
// sub-check of the given search-param combination. subCheckID is the completed
// sub-check the snapshot is built from and paramID is the search-param combination
// GUID. The API returns 404 when the sub-check is missing or belongs to another
// project. With WithPublicMode this can be read anonymously for public projects.
func (s *ChartsService) Circle(ctx context.Context, projectID string, subCheckID int, paramID string) (*CircleChartResponse, error) {
	q := url.Values{}
	q.Set("subCheckId", strconv.Itoa(subCheckID))
	q.Set("paramId", paramID)
	var out CircleChartResponse
	if err := s.client.do(ctx, http.MethodGet, fmt.Sprintf("/projects/%s/charts/circle", projectID), q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// TopPercent returns the six position-bucket time-series for the period, where
// each point's Value is the percent share of phrases in that bucket at the check.
// Empty data yields HTTP 200 with empty series (never a 404). With WithPublicMode
// this can be read anonymously for public projects.
func (s *ChartsService) TopPercent(ctx context.Context, projectID string, p ChartQuery) (*TopBucketsChartResponse, error) {
	var out TopBucketsChartResponse
	if err := s.client.do(ctx, http.MethodGet, fmt.Sprintf("/projects/%s/charts/top-percent", projectID), p.values(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// TopAbs returns the six position-bucket time-series for the period, where each
// point's Value is the absolute count of phrases in that bucket at the check (same
// shape as TopPercent, different metric). Empty data yields HTTP 200 with empty
// series. With WithPublicMode this can be read anonymously for public projects.
func (s *ChartsService) TopAbs(ctx context.Context, projectID string, p ChartQuery) (*TopBucketsChartResponse, error) {
	var out TopBucketsChartResponse
	if err := s.client.do(ctx, http.MethodGet, fmt.Sprintf("/projects/%s/charts/top-abs", projectID), p.values(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Visibility returns the single visibility time-series for the period, where each
// point's Value is the visibility metric (0-100, higher is better). Empty data
// yields HTTP 200 with an empty series. With WithPublicMode this can be read
// anonymously for public projects.
func (s *ChartsService) Visibility(ctx context.Context, projectID string, p ChartQuery) (*SeriesChartResponse, error) {
	var out SeriesChartResponse
	if err := s.client.do(ctx, http.MethodGet, fmt.Sprintf("/projects/%s/charts/visibility", projectID), p.values(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// AvgPositions returns the single average-position time-series for the period,
// where each point's Value is the average position (lower is better; missing or
// not-found phrases are penalized to the TOP depth). Empty data yields HTTP 200
// with an empty series. With WithPublicMode this can be read anonymously for
// public projects.
func (s *ChartsService) AvgPositions(ctx context.Context, projectID string, p ChartQuery) (*SeriesChartResponse, error) {
	var out SeriesChartResponse
	if err := s.client.do(ctx, http.MethodGet, fmt.Sprintf("/projects/%s/charts/avg-positions", projectID), p.values(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
