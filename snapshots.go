package serpsu25

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// SnapshotTimelineResponse is one completed snapshot (a sub_check = a single finished
// position measurement) for a given search parameter, returned by Snapshots.Timeline.
// Both timestamps are UTC; the timeline is sorted by Finished descending.
type SnapshotTimelineResponse struct {
	ID       int       `json:"id"`
	Started  time.Time `json:"started"`
	Finished time.Time `json:"finished"`
}

// SnapshotDetailsResponse holds the aggregate metrics of one snapshot plus each
// metric's delta versus the nearest previous completed snapshot with the same search
// engine, region, device and TOP size. Every metric and diff is nullable on the wire:
// base metrics are nil until the worker fills them at session finalization, Trend is
// nil when fewer than three snapshots exist, and TrendDiff is nil whenever Trend is.
// AvgPositionDiff is positive when the average position got WORSE (lower is better).
type SnapshotDetailsResponse struct {
	ID              int      `json:"id"`
	Visibility      *float64 `json:"visibility"`
	VisibilityDiff  *float64 `json:"visibilityDiff"`
	AvgPosition     *float64 `json:"avgPosition"`
	AvgPositionDiff *float64 `json:"avgPositionDiff"`
	Trend           *float64 `json:"trend"`
	TrendDiff       *float64 `json:"trendDiff"`
}

// Timeline returns the completed snapshots for one search parameter (search engine +
// region + TOP + device) of the project, newest first (max 1000 items). parameterID
// is a SearchReportParameter Id from the project's search context; the API returns
// 404 when it is absent in the project. A completed snapshot appears immediately even
// while its parent check is still running. The empty timeline is a valid result.
// With WithPublicMode this can be read anonymously for public projects.
func (s *SnapshotsService) Timeline(ctx context.Context, projectID, parameterID string) ([]SnapshotTimelineResponse, error) {
	q := url.Values{}
	q.Set("parameterId", parameterID)
	var out []SnapshotTimelineResponse
	if err := s.client.do(ctx, http.MethodGet, fmt.Sprintf("/projects/%s/snapshots", projectID), q, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// Details returns the aggregate metrics of a single snapshot and their deltas versus
// the nearest previous completed snapshot with the same search parameter. snapshotID
// is a SnapshotTimelineResponse.ID from Timeline. The API returns 404 when the
// snapshot does not exist or belongs to another project. With WithPublicMode this can
// be read anonymously for public projects.
func (s *SnapshotsService) Details(ctx context.Context, projectID string, snapshotID int) (*SnapshotDetailsResponse, error) {
	path := fmt.Sprintf("/projects/%s/snapshots/%s/details", projectID, strconv.Itoa(snapshotID))
	var out SnapshotDetailsResponse
	if err := s.client.do(ctx, http.MethodGet, path, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// AvailableFrequencies returns the distinct phrase-frequency syntaxes that actually
// have records for the snapshot's phrases. snapshotID is a SnapshotTimelineResponse.ID
// from Timeline. The order is not guaranteed, and unlike the other endpoints this one
// does not 404 on a missing or foreign snapshotId — it returns an empty slice. With
// WithPublicMode this can be read anonymously for public projects.
func (s *SnapshotsService) AvailableFrequencies(ctx context.Context, projectID string, snapshotID int) ([]Syntax, error) {
	path := fmt.Sprintf("/projects/%s/snapshots/%s/available-frequencies", projectID, strconv.Itoa(snapshotID))
	var out []Syntax
	if err := s.client.do(ctx, http.MethodGet, path, nil, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}
