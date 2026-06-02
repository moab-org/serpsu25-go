package serpsu25

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

// ReportColumnsSettings toggles which optional columns appear in an exported
// XLSX/ZIP report. Every field defaults to true on the server, so leaving the
// struct zero-valued (all false) hides every optional column; set the columns
// you want explicitly. The same settings apply to every file in a batch export.
type ReportColumnsSettings struct {
	ShowTags        bool `json:"showTags"`
	ShowGroups      bool `json:"showGroups"`
	ShowTargetURL   bool `json:"showTargetUrl"`
	ShowCommercial  bool `json:"showCommercial"`
	ShowRelevantURL bool `json:"showRelevantUrl"`
}

// ExportCompareRequest is the body of Compare: the same Filter and Data as a
// compare report (see GetSnapshotRowsRequest) plus the column selection for the
// generated file. Filter pagination DOES apply to a single export — set
// Filter.AddPagination to false to export every phrase instead of only the first
// page. Data.SelectedParameterID is required (404 if it is not found in the
// project) even though it only selects the search parameter.
type ExportCompareRequest struct {
	Filter  PositionalFilterRequest `json:"filter"`
	Data    SnapshotDataContext     `json:"data"`
	Columns ReportColumnsSettings   `json:"columns"`
}

// ExportHistoryRequest is the body of History: the same Filter and Data as a
// history report (see GetHistoryRowsRequest) plus the column selection. Filter
// pagination applies — set Filter.AddPagination to false to export every phrase.
// Data.DateFrom/DateTo bound the snapshot-date range, Data.IsDescending orders
// the date columns (newest first by default) and Data.SelectedParameterID is
// required (404 if absent).
type ExportHistoryRequest struct {
	Filter  PositionalFilterRequest `json:"filter"`
	Data    HistoryDataContext      `json:"data"`
	Columns ReportColumnsSettings   `json:"columns"`
}

// BatchExportCompareRequest is the body of CompareBatch: a compare XLSX is
// generated per project and all of them are zipped into one archive.
// ProjectParameters maps each project id to the search-parameter id to export
// for it; View permission is required on every project. SelectedSyntaxes holds
// Syntax enum ids for the frequency columns (empty = none). Batch exports always
// compare the latest snapshot to the previous one and ignore phrase filters and
// pagination (every visible phrase is exported).
type BatchExportCompareRequest struct {
	ProjectParameters map[string]string     `json:"projectParameters"`
	Columns           ReportColumnsSettings `json:"columns"`
	SelectedSyntaxes  []int                 `json:"selectedSyntaxes"`
}

// BatchExportHistoryRequest is the body of HistoryBatch: a history XLSX is
// generated per project over [DateFrom; DateTo] and all of them are zipped into
// one archive. ProjectParameters maps each project id to the search-parameter id
// to export for it; View permission is required on every project. DateFrom and
// DateTo are required in practice — omitting them yields an empty range and a 404.
// Date columns are always ascending in batch mode. SelectedSyntaxes holds Syntax
// enum ids for the frequency columns. Phrase filters and pagination are ignored.
type BatchExportHistoryRequest struct {
	ProjectParameters map[string]string     `json:"projectParameters"`
	Columns           ReportColumnsSettings `json:"columns"`
	SelectedSyntaxes  []int                 `json:"selectedSyntaxes"`
	DateFrom          time.Time             `json:"dateFrom"`
	DateTo            time.Time             `json:"dateTo"`
}

// Compare generates a compare-slice XLSX for one snapshot of the project and
// returns a temporary pre-signed download URL (the file body is never returned).
// Set req.Filter.AddPagination to false to export all phrases rather than only the
// first page. req.Data.SelectedParameterID is required (404 if not found). It is
// read-only; with WithPublicMode it can be run anonymously for public projects.
func (s *ExportService) Compare(ctx context.Context, projectID string, req ExportCompareRequest) (*FileURLResponse, error) {
	var out FileURLResponse
	if err := s.client.do(ctx, http.MethodPost, fmt.Sprintf("/projects/%s/export/compare", projectID), nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// History generates a position-history XLSX over [req.Data.DateFrom; req.Data.DateTo]
// for one search parameter of the project and returns a temporary pre-signed
// download URL. Set req.Filter.AddPagination to false to export all phrases.
// req.Data.SelectedParameterID is required (404 if not found). It is read-only;
// with WithPublicMode it can be run anonymously for public projects.
func (s *ExportService) History(ctx context.Context, projectID string, req ExportHistoryRequest) (*FileURLResponse, error) {
	var out FileURLResponse
	if err := s.client.do(ctx, http.MethodPost, fmt.Sprintf("/projects/%s/export/history", projectID), nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CompareBatch generates one compare XLSX per project in req.ProjectParameters,
// zips them into a single archive and returns a temporary pre-signed download URL
// to the .zip. View permission is required on every project; public mode is not
// supported. Filters and pagination are ignored. An empty/invalid request yields
// 400; a request that produces no file yields 404.
func (s *ExportService) CompareBatch(ctx context.Context, req BatchExportCompareRequest) (*FileURLResponse, error) {
	var out FileURLResponse
	if err := s.client.do(ctx, http.MethodPost, "/projects/export/compare/batch", nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// HistoryBatch generates one history XLSX per project in req.ProjectParameters over
// [req.DateFrom; req.DateTo], zips them into a single archive and returns a
// temporary pre-signed download URL to the .zip. View permission is required on
// every project; public mode is not supported. DateFrom/DateTo are required (an
// empty range yields 404). Date columns are always ascending. An empty/invalid
// request yields 400; a request that produces no file yields 404.
func (s *ExportService) HistoryBatch(ctx context.Context, req BatchExportHistoryRequest) (*FileURLResponse, error) {
	var out FileURLResponse
	if err := s.client.do(ctx, http.MethodPost, "/projects/export/history/batch", nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
