package serpsu25

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestExport_Compare(t *testing.T) {
	var gotBody ExportCompareRequest
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v2/projects/p-1/export/compare" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		io.WriteString(w, `{"url":"https://minio/reports/u/2026-06-02/compare.xlsx?sig=abc"}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	req := ExportCompareRequest{
		Filter: PositionalFilterRequest{
			PhraseFilterRequest: PhraseFilterRequest{
				PageSize:      50,
				PageNumber:    1,
				AddPagination: false,
				SortField:     "Phrase",
				IsAsc:         true,
			},
		},
		Data: SnapshotDataContext{
			MainSnapshotID:      101,
			CompareSnapshotID:   ptr(99),
			SelectedSyntaxes:    []int{0, 1},
			SelectedParameterID: "param-1",
		},
		Columns: ReportColumnsSettings{
			ShowTags:        true,
			ShowGroups:      true,
			ShowTargetURL:   false,
			ShowCommercial:  true,
			ShowRelevantURL: false,
		},
	}
	out, err := c.Export.Compare(t.Context(), "p-1", req)
	if err != nil {
		t.Fatal(err)
	}
	if gotBody.Data.MainSnapshotID != 101 {
		t.Fatalf("mainSnapshotId=%d", gotBody.Data.MainSnapshotID)
	}
	if gotBody.Data.CompareSnapshotID == nil || *gotBody.Data.CompareSnapshotID != 99 {
		t.Fatalf("compareSnapshotId=%v", gotBody.Data.CompareSnapshotID)
	}
	if gotBody.Data.SelectedParameterID != "param-1" {
		t.Fatalf("selectedParameterId=%q", gotBody.Data.SelectedParameterID)
	}
	if gotBody.Filter.AddPagination {
		t.Fatalf("addPagination should be false to export all")
	}
	if gotBody.Columns.ShowTags != true || gotBody.Columns.ShowTargetURL != false {
		t.Fatalf("columns: %+v", gotBody.Columns)
	}
	if out.URL != "https://minio/reports/u/2026-06-02/compare.xlsx?sig=abc" {
		t.Fatalf("url=%q", out.URL)
	}
}

func TestExport_Compare_ColumnsSerialized(t *testing.T) {
	var raw map[string]json.RawMessage
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		io.WriteString(w, `{"url":"x"}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	_, err := c.Export.Compare(t.Context(), "p-1", ExportCompareRequest{})
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"filter", "data", "columns"} {
		if _, ok := raw[key]; !ok {
			t.Fatalf("expected %q in body, got %v", key, raw)
		}
	}
	var cols map[string]json.RawMessage
	if err := json.Unmarshal(raw["columns"], &cols); err != nil {
		t.Fatalf("columns not an object: %v", err)
	}
	for _, key := range []string{"showTags", "showGroups", "showTargetUrl", "showCommercial", "showRelevantUrl"} {
		if _, ok := cols[key]; !ok {
			t.Fatalf("expected %q in columns, got %v", key, cols)
		}
	}
}

func TestExport_History(t *testing.T) {
	var gotBody ExportHistoryRequest
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v2/projects/p-2/export/history" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		io.WriteString(w, `{"url":"https://minio/reports/u/2026-06-02/history.xlsx?sig=def"}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	req := ExportHistoryRequest{
		Filter: PositionalFilterRequest{
			PhraseFilterRequest: PhraseFilterRequest{
				PageSize:      50,
				PageNumber:    1,
				AddPagination: false,
				SortField:     "Phrase",
			},
		},
		Data: HistoryDataContext{
			DateFrom:            from,
			DateTo:              to,
			SelectedSyntaxes:    []int{2},
			SelectedParameterID: "param-9",
			IsDescending:        true,
		},
		Columns: ReportColumnsSettings{ShowTags: true},
	}
	out, err := c.Export.History(t.Context(), "p-2", req)
	if err != nil {
		t.Fatal(err)
	}
	if !gotBody.Data.DateFrom.Equal(from) || !gotBody.Data.DateTo.Equal(to) {
		t.Fatalf("dates: from=%v to=%v", gotBody.Data.DateFrom, gotBody.Data.DateTo)
	}
	if gotBody.Data.SelectedParameterID != "param-9" {
		t.Fatalf("selectedParameterId=%q", gotBody.Data.SelectedParameterID)
	}
	if !gotBody.Data.IsDescending {
		t.Fatalf("isDescending should be true")
	}
	if out.URL != "https://minio/reports/u/2026-06-02/history.xlsx?sig=def" {
		t.Fatalf("url=%q", out.URL)
	}
}

func TestExport_CompareBatch(t *testing.T) {
	var gotBody BatchExportCompareRequest
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v2/projects/export/compare/batch" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		io.WriteString(w, `{"url":"https://minio/reports/u/batch_compare_20260602.zip?sig=ghi"}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	req := BatchExportCompareRequest{
		ProjectParameters: map[string]string{
			"proj-a": "par-a",
			"proj-b": "par-b",
		},
		Columns:          ReportColumnsSettings{ShowGroups: true},
		SelectedSyntaxes: []int{0, 3},
	}
	out, err := c.Export.CompareBatch(t.Context(), req)
	if err != nil {
		t.Fatal(err)
	}
	if len(gotBody.ProjectParameters) != 2 || gotBody.ProjectParameters["proj-a"] != "par-a" {
		t.Fatalf("projectParameters=%v", gotBody.ProjectParameters)
	}
	if len(gotBody.SelectedSyntaxes) != 2 || gotBody.SelectedSyntaxes[0] != 0 || gotBody.SelectedSyntaxes[1] != 3 {
		t.Fatalf("selectedSyntaxes=%v", gotBody.SelectedSyntaxes)
	}
	if out.URL != "https://minio/reports/u/batch_compare_20260602.zip?sig=ghi" {
		t.Fatalf("url=%q", out.URL)
	}
}

func TestExport_CompareBatch_DoesNotSendProjectIds(t *testing.T) {
	var raw map[string]json.RawMessage
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		io.WriteString(w, `{"url":"x"}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	_, err := c.Export.CompareBatch(t.Context(), BatchExportCompareRequest{
		ProjectParameters: map[string]string{"proj-a": "par-a"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := raw["projectIds"]; ok {
		t.Fatalf("projectIds is computed get-only and must not be sent, body=%v", raw)
	}
	if _, ok := raw["projectParameters"]; !ok {
		t.Fatalf("projectParameters missing, body=%v", raw)
	}
}

func TestExport_HistoryBatch(t *testing.T) {
	var gotBody BatchExportHistoryRequest
	from := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v2/projects/export/history/batch" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		io.WriteString(w, `{"url":"https://minio/reports/u/batch_history_20260602.zip?sig=jkl"}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	req := BatchExportHistoryRequest{
		ProjectParameters: map[string]string{"proj-x": "par-x"},
		SelectedSyntaxes:  []int{1},
		DateFrom:          from,
		DateTo:            to,
	}
	out, err := c.Export.HistoryBatch(t.Context(), req)
	if err != nil {
		t.Fatal(err)
	}
	if len(gotBody.ProjectParameters) != 1 || gotBody.ProjectParameters["proj-x"] != "par-x" {
		t.Fatalf("projectParameters=%v", gotBody.ProjectParameters)
	}
	if !gotBody.DateFrom.Equal(from) || !gotBody.DateTo.Equal(to) {
		t.Fatalf("dates: from=%v to=%v", gotBody.DateFrom, gotBody.DateTo)
	}
	if out.URL != "https://minio/reports/u/batch_history_20260602.zip?sig=jkl" {
		t.Fatalf("url=%q", out.URL)
	}
}

func TestExport_HistoryBatch_SendsDateFields(t *testing.T) {
	var raw map[string]json.RawMessage
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		io.WriteString(w, `{"url":"x"}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	_, err := c.Export.HistoryBatch(t.Context(), BatchExportHistoryRequest{
		ProjectParameters: map[string]string{"proj-x": "par-x"},
		DateFrom:          time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC),
		DateTo:            time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"dateFrom", "dateTo", "projectParameters", "columns", "selectedSyntaxes"} {
		if _, ok := raw[key]; !ok {
			t.Fatalf("expected %q in body, got %v", key, raw)
		}
	}
	if _, ok := raw["projectIds"]; ok {
		t.Fatalf("projectIds must not be sent, body=%v", raw)
	}
}
