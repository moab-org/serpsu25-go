package serpsu25

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestReport_WebRows(t *testing.T) {
	var gotBody PhraseFilterRequest
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v2/projects/p-1/report/rows/web" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		io.WriteString(w, `{"items":[{"id":7,"phrase":"buy shoes","tag":"comm","group":"g1","targetUrl":"https://x/shoes"},{"id":8,"phrase":"running shoes","tag":null,"group":null,"targetUrl":null}],"totalCount":2}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	req := PhraseFilterRequest{
		SearchPattern: ptr("shoes"),
		Tags:          []string{"comm", ""},
		PageSize:      50,
		PageNumber:    1,
		AddPagination: true,
		SortField:     "Phrase",
		IsAsc:         true,
	}
	out, err := c.Report.WebRows(t.Context(), "p-1", req)
	if err != nil {
		t.Fatal(err)
	}
	if gotBody.SearchPattern == nil || *gotBody.SearchPattern != "shoes" {
		t.Fatalf("searchPattern=%v", gotBody.SearchPattern)
	}
	if len(gotBody.Tags) != 2 || gotBody.Tags[0] != "comm" || gotBody.Tags[1] != "" {
		t.Fatalf("tags=%v", gotBody.Tags)
	}
	if gotBody.PageSize != 50 || gotBody.PageNumber != 1 || gotBody.SortField != "Phrase" || !gotBody.IsAsc {
		t.Fatalf("filter scalars: %+v", gotBody)
	}
	if out.TotalCount != 2 || len(out.Items) != 2 {
		t.Fatalf("paging: %+v", out)
	}
	if out.Items[0].ID != 7 || out.Items[0].Phrase != "buy shoes" {
		t.Fatalf("item0: %+v", out.Items[0])
	}
	if out.Items[0].Tag == nil || *out.Items[0].Tag != "comm" {
		t.Fatalf("item0 tag: %v", out.Items[0].Tag)
	}
	if out.Items[1].Tag != nil || out.Items[1].Group != nil || out.Items[1].TargetURL != nil {
		t.Fatalf("item1 nullables: %+v", out.Items[1])
	}
}

func TestReport_WebRows_OmitsOptionalFields(t *testing.T) {
	var raw map[string]json.RawMessage
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		io.WriteString(w, `{"items":[],"totalCount":0}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	_, err := c.Report.WebRows(t.Context(), "p-1", PhraseFilterRequest{
		PageSize:   50,
		PageNumber: 1,
		SortField:  "Phrase",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := raw["searchPattern"]; ok {
		t.Fatalf("searchPattern should be omitted, body=%v", raw)
	}
	if _, ok := raw["tags"]; ok {
		t.Fatalf("tags should be omitted, body=%v", raw)
	}
}

func TestReport_CompareRows(t *testing.T) {
	var gotBody GetSnapshotRowsRequest
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v2/projects/p-1/report/rows/compare" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		io.WriteString(w, `{"items":[{"id":7,"phrase":"buy shoes","tag":"comm","group":null,"targetUrl":null,"position":3,"positionDiff":2,"relevantUrl":"https://x/shoes","frequencies":{"0":1200,"1":340},"sources":["wiki","map"],"commercial":85,"competitorPositions":{}}],"totalCount":1}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	req := GetSnapshotRowsRequest{
		Filter: PositionalFilterRequest{
			PhraseFilterRequest: PhraseFilterRequest{
				PageSize:   50,
				PageNumber: 1,
				SortField:  "Position",
				IsAsc:      true,
			},
			ReferenceSnapshotId: ptr(42),
			MinPos:              ptr(1),
			MaxPos:              ptr(10),
			FastFilters:         []QuickFilter{QuickFilterTop10In},
		},
		Data: SnapshotDataContext{
			MainSnapshotID:      42,
			CompareSnapshotID:   ptr(40),
			SelectedSyntaxes:    []int{0, 1},
			SelectedParameterID: "par-1",
		},
	}
	out, err := c.Report.CompareRows(t.Context(), "p-1", req)
	if err != nil {
		t.Fatal(err)
	}
	if gotBody.Data.MainSnapshotID != 42 {
		t.Fatalf("mainSnapshotId=%d", gotBody.Data.MainSnapshotID)
	}
	if gotBody.Data.CompareSnapshotID == nil || *gotBody.Data.CompareSnapshotID != 40 {
		t.Fatalf("compareSnapshotId=%v", gotBody.Data.CompareSnapshotID)
	}
	if len(gotBody.Filter.FastFilters) != 1 || gotBody.Filter.FastFilters[0] != QuickFilterTop10In {
		t.Fatalf("fastFilters=%v", gotBody.Filter.FastFilters)
	}
	if gotBody.Filter.ReferenceSnapshotId == nil || *gotBody.Filter.ReferenceSnapshotId != 42 {
		t.Fatalf("referenceSnapshotId=%v", gotBody.Filter.ReferenceSnapshotId)
	}
	if gotBody.Filter.PageSize != 50 || gotBody.Filter.SortField != "Position" {
		t.Fatalf("filter inherited: %+v", gotBody.Filter)
	}
	if out.TotalCount != 1 || len(out.Items) != 1 {
		t.Fatalf("paging: %+v", out)
	}
	row := out.Items[0]
	if row.ID != 7 || row.Phrase != "buy shoes" {
		t.Fatalf("row skeleton: %+v", row)
	}
	if row.Tag == nil || *row.Tag != "comm" {
		t.Fatalf("row tag=%v", row.Tag)
	}
	if row.Position == nil || *row.Position != 3 {
		t.Fatalf("position=%v", row.Position)
	}
	if row.PositionDiff == nil || *row.PositionDiff != 2 {
		t.Fatalf("positionDiff=%v", row.PositionDiff)
	}
	if row.RelevantURL == nil || *row.RelevantURL != "https://x/shoes" {
		t.Fatalf("relevantUrl=%v", row.RelevantURL)
	}
	if row.Frequencies[0] != 1200 || row.Frequencies[1] != 340 {
		t.Fatalf("frequencies=%v", row.Frequencies)
	}
	if len(row.Sources) != 2 || row.Sources[0] != "wiki" {
		t.Fatalf("sources=%v", row.Sources)
	}
	if row.Commercial == nil || *row.Commercial != 85 {
		t.Fatalf("commercial=%v", row.Commercial)
	}
	if len(row.CompetitorPositions) != 0 {
		t.Fatalf("competitorPositions=%v", row.CompetitorPositions)
	}
}

func TestReport_HistoryRows(t *testing.T) {
	var gotBody GetHistoryRowsRequest
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v2/projects/p-1/report/rows/history" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		io.WriteString(w, `{"items":[{"id":7,"phrase":"buy shoes","tag":null,"group":null,"targetUrl":null,"history":{"2026-05-01T00:00:00":{"date":"2026-05-01T00:00:00","position":5,"positionDiff":null,"relevantUrl":"https://x/a","sources":["wiki"],"frequencies":{"0":900},"snapshotId":41,"commercial":70,"competitorPositions":{}},"2026-05-15T00:00:00":{"date":"2026-05-15T00:00:00","position":3,"positionDiff":2,"relevantUrl":"https://x/b","sources":null,"frequencies":{},"snapshotId":42,"commercial":null,"competitorPositions":{}}}}],"totalCount":1}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	from := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 5, 31, 0, 0, 0, 0, time.UTC)
	req := GetHistoryRowsRequest{
		Filter: PositionalFilterRequest{
			PhraseFilterRequest: PhraseFilterRequest{
				PageSize:   50,
				PageNumber: 1,
				SortField:  "Phrase",
				IsAsc:      true,
			},
		},
		Data: HistoryDataContext{
			DateFrom:            from,
			DateTo:              to,
			SelectedSyntaxes:    []int{0},
			SelectedParameterID: "par-1",
			IsDescending:        true,
		},
	}
	out, err := c.Report.HistoryRows(t.Context(), "p-1", req)
	if err != nil {
		t.Fatal(err)
	}
	if !gotBody.Data.DateFrom.Equal(from) || !gotBody.Data.DateTo.Equal(to) {
		t.Fatalf("dates: %v %v", gotBody.Data.DateFrom, gotBody.Data.DateTo)
	}
	if gotBody.Data.SelectedParameterID != "par-1" {
		t.Fatalf("selectedParameterId=%q", gotBody.Data.SelectedParameterID)
	}
	if out.TotalCount != 1 || len(out.Items) != 1 {
		t.Fatalf("paging: %+v", out)
	}
	row := out.Items[0]
	if row.ID != 7 || row.Phrase != "buy shoes" {
		t.Fatalf("row skeleton: %+v", row)
	}
	if len(row.History) != 2 {
		t.Fatalf("history len=%d", len(row.History))
	}
	p1, ok := row.History["2026-05-01T00:00:00"]
	if !ok {
		t.Fatalf("missing first history key, keys=%v", row.History)
	}
	if p1.Position == nil || *p1.Position != 5 {
		t.Fatalf("p1 position=%v", p1.Position)
	}
	if p1.PositionDiff != nil {
		t.Fatalf("p1 positionDiff should be nil, got %v", p1.PositionDiff)
	}
	if p1.SnapshotID != 41 {
		t.Fatalf("p1 snapshotId=%d", p1.SnapshotID)
	}
	if len(p1.Sources) != 1 || p1.Sources[0] != "wiki" {
		t.Fatalf("p1 sources=%v", p1.Sources)
	}
	if p1.Frequencies[0] != 900 {
		t.Fatalf("p1 frequencies=%v", p1.Frequencies)
	}
	if p1.Commercial == nil || *p1.Commercial != 70 {
		t.Fatalf("p1 commercial=%v", p1.Commercial)
	}
	p2 := row.History["2026-05-15T00:00:00"]
	if p2.PositionDiff == nil || *p2.PositionDiff != 2 {
		t.Fatalf("p2 positionDiff=%v", p2.PositionDiff)
	}
	if p2.Sources != nil {
		t.Fatalf("p2 sources should be nil, got %v", p2.Sources)
	}
	if p2.Commercial != nil {
		t.Fatalf("p2 commercial should be nil, got %v", p2.Commercial)
	}
	if len(p2.Frequencies) != 0 {
		t.Fatalf("p2 frequencies should be empty, got %v", p2.Frequencies)
	}
}
