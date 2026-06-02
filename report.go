package serpsu25

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

// PhraseFilterRequest is the base filter for report row queries: phrase word search,
// tag/group/target-url filters and pagination/sorting of the phrase skeleton. It is the
// full body of WebRows and the embedded base of PositionalFilterRequest used by the
// compare/history endpoints. An empty string "" inside Tags/Groups/TargetUrls means
// "without tag/group/url". For WebRows only SortField values Phrase/Tag/Group/TargetUrl
// are effective. PageNumber is 1-based; when AddPagination is false the server may
// return up to 200000 rows.
type PhraseFilterRequest struct {
	SearchPattern *string  `json:"searchPattern,omitempty"`
	Tags          []string `json:"tags,omitempty"`
	Groups        []string `json:"groups,omitempty"`
	TargetUrls    []string `json:"targetUrls,omitempty"`
	PageSize      int      `json:"pageSize"`
	PageNumber    int      `json:"pageNumber"`
	AddPagination bool     `json:"addPagination"`
	SortField     string   `json:"sortField"`
	IsAsc         bool     `json:"isAsc"`
}

// PositionalFilterRequest extends PhraseFilterRequest with positional and dynamics
// criteria used as the Filter of compare and history requests. The positional fields
// only take effect when ReferenceSnapshotId is set; FastFilters (dynamics quick-filters)
// also require CompareSnapshotId; frequency bounds additionally require
// FilterFrequencySyntaxId. In positional mode SortField may also be
// Position/Frequency/Commercial/RelevantUrl/Diff.
type PositionalFilterRequest struct {
	PhraseFilterRequest
	ReferenceSnapshotId     *int          `json:"referenceSnapshotId,omitempty"`
	MinPos                  *int          `json:"minPos,omitempty"`
	MaxPos                  *int          `json:"maxPos,omitempty"`
	RelevantUrls            []string      `json:"relevantUrls,omitempty"`
	FastFilters             []QuickFilter `json:"fastFilters,omitempty"`
	MinFreq                 *int          `json:"minFreq,omitempty"`
	MaxFreq                 *int          `json:"maxFreq,omitempty"`
	FilterFrequencySyntaxId *int          `json:"filterFrequencySyntaxId,omitempty"`
	CompareSnapshotId       *int          `json:"compareSnapshotId,omitempty"`
}

// GetSnapshotRowsRequest is the body of CompareRows: a filter plus a data context
// selecting the main snapshot (current positions) and an optional compare snapshot.
type GetSnapshotRowsRequest struct {
	Filter PositionalFilterRequest `json:"filter"`
	Data   SnapshotDataContext     `json:"data"`
}

// SnapshotDataContext selects which snapshots and frequency syntaxes the compare report
// reads. MainSnapshotID is the source of current positions; CompareSnapshotID enables
// PositionDiff. SelectedSyntaxes holds Syntax enum ids — an empty slice pulls no
// frequencies. SelectedParameterID is ignored by the compare endpoint.
type SnapshotDataContext struct {
	MainSnapshotID      int    `json:"mainSnapshotId"`
	CompareSnapshotID   *int   `json:"compareSnapshotId,omitempty"`
	SelectedSyntaxes    []int  `json:"selectedSyntaxes"`
	SelectedParameterID string `json:"selectedParameterId"`
}

// GetHistoryRowsRequest is the body of HistoryRows: a filter plus a data context
// selecting the period, the search parameter and the frequency syntaxes.
type GetHistoryRowsRequest struct {
	Filter PositionalFilterRequest `json:"filter"`
	Data   HistoryDataContext      `json:"data"`
}

// HistoryDataContext defines the history window. DateFrom/DateTo bound the period
// (inclusive). SelectedSyntaxes holds Syntax enum ids (empty = no frequencies).
// SelectedParameterID is the search parameter (engine + region + TOP + device) and is
// REQUIRED — the server returns 404 if it is not found in the project. IsDescending is
// accepted but does not actually affect ordering (the date keys define order).
type HistoryDataContext struct {
	DateFrom            time.Time `json:"dateFrom"`
	DateTo              time.Time `json:"dateTo"`
	SelectedSyntaxes    []int     `json:"selectedSyntaxes"`
	SelectedParameterID string    `json:"selectedParameterId"`
	IsDescending        bool      `json:"isDescending"`
}

// PhraseViewRow is the flat phrase skeleton returned by WebRows: identity and grouping
// only, with no positions or frequencies. It is also embedded in the compare and history
// row views.
type PhraseViewRow struct {
	ID        int     `json:"id"`
	Phrase    string  `json:"phrase"`
	Tag       *string `json:"tag"`
	Group     *string `json:"group"`
	TargetURL *string `json:"targetUrl"`
}

// SnapshotReportRowView is one compare-report row: the phrase skeleton plus its position
// in the main snapshot and the change versus the compare snapshot. PositionDiff is
// compare - main (> 0 means improvement) and is nil when there is no compare snapshot or
// no data. Frequencies maps Syntax enum id to frequency value. Sources is nil unless the
// project has ShowSource enabled. CompetitorPositions is always empty here (populated
// only by export endpoints).
type SnapshotReportRowView struct {
	PhraseViewRow
	Position            *int            `json:"position"`
	PositionDiff        *int            `json:"positionDiff"`
	RelevantURL         *string         `json:"relevantUrl"`
	Frequencies         map[int]int     `json:"frequencies"`
	Sources             []string        `json:"sources"`
	Commercial          *int            `json:"commercial"`
	CompetitorPositions map[string]*int `json:"competitorPositions"`
}

// HistoryReportRowView is one history-report row: the phrase skeleton plus a map of
// position-history points keyed by the snapshot completion date (an ISO-8601 string as
// serialized by the backend). History is empty when there is no data in the period.
type HistoryReportRowView struct {
	PhraseViewRow
	History map[string]HistoryPoint `json:"history"`
}

// HistoryPoint is a single position-history point. PositionDiff is the chained delta
// prev - curr (> 0 means the position improved) and is nil for the first point of the
// chain. Frequencies maps Syntax enum id to frequency value. Sources is nil unless the
// project has ShowSource enabled. CompetitorPositions is always empty here (export only).
type HistoryPoint struct {
	Date                Date            `json:"date"`
	Position            *int            `json:"position"`
	PositionDiff        *int            `json:"positionDiff"`
	RelevantURL         *string         `json:"relevantUrl"`
	Sources             []string        `json:"sources"`
	Frequencies         map[int]int     `json:"frequencies"`
	SnapshotID          int             `json:"snapshotId"`
	Commercial          *int            `json:"commercial"`
	CompetitorPositions map[string]*int `json:"competitorPositions"`
}

func (s *ReportService) base(projectID string) string {
	return fmt.Sprintf("/projects/%s/report", projectID)
}

// WebRows returns a paginated, position-less phrase skeleton (id/phrase/tag/group/target
// url) for the project, filtered by the request's word search and tag/group/target-url
// filters and sorted by SortField. It is read-only and always applies the project's
// visibility and ownership filters. With WithPublicMode it can be read anonymously for
// public projects.
func (s *ReportService) WebRows(ctx context.Context, projectID string, req PhraseFilterRequest) (*PagedResult[PhraseViewRow], error) {
	var out PagedResult[PhraseViewRow]
	if err := s.client.do(ctx, http.MethodPost, s.base(projectID)+"/rows/web", nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CompareRows returns a paginated set of phrases with their positions in the main
// snapshot (req.Data.MainSnapshotID) and the change versus an optional compare snapshot
// (req.Data.CompareSnapshotID). Positional filters and sorts apply when
// req.Filter.ReferenceSnapshotId is set; frequencies are pulled only when
// req.Data.SelectedSyntaxes is non-empty. It is read-only. With WithPublicMode it can be
// read anonymously for public projects.
func (s *ReportService) CompareRows(ctx context.Context, projectID string, req GetSnapshotRowsRequest) (*PagedResult[SnapshotReportRowView], error) {
	var out PagedResult[SnapshotReportRowView]
	if err := s.client.do(ctx, http.MethodPost, s.base(projectID)+"/rows/compare", nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// HistoryRows returns a paginated set of phrases each with a map of position-history
// points over [req.Data.DateFrom; req.Data.DateTo] for one search parameter
// (req.Data.SelectedParameterID, required — 404 if absent). Frequencies are included only
// when req.Data.SelectedSyntaxes is non-empty. It is read-only. With WithPublicMode it
// can be read anonymously for public projects.
func (s *ReportService) HistoryRows(ctx context.Context, projectID string, req GetHistoryRowsRequest) (*PagedResult[HistoryReportRowView], error) {
	var out PagedResult[HistoryReportRowView]
	if err := s.client.do(ctx, http.MethodPost, s.base(projectID)+"/rows/history", nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
