package serpsu25

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestSnapshots_Timeline(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v2/projects/p-1/snapshots" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		if got := r.URL.Query().Get("parameterId"); got != "par-9" {
			t.Fatalf("parameterId=%q", got)
		}
		io.WriteString(w, `[{"id":42,"started":"2026-05-01T10:00:00Z","finished":"2026-05-01T10:05:00Z"},{"id":41,"started":"2026-04-01T10:00:00Z","finished":"2026-04-01T10:05:00Z"}]`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	out, err := c.Snapshots.Timeline(t.Context(), "p-1", "par-9")
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 2 {
		t.Fatalf("len=%d", len(out))
	}
	if out[0].ID != 42 {
		t.Fatalf("id=%d", out[0].ID)
	}
	wantStart := time.Date(2026, 5, 1, 10, 0, 0, 0, time.UTC)
	if !out[0].Started.Time().Equal(wantStart) {
		t.Fatalf("started=%v", out[0].Started)
	}
	wantFinish := time.Date(2026, 5, 1, 10, 5, 0, 0, time.UTC)
	if !out[0].Finished.Time().Equal(wantFinish) {
		t.Fatalf("finished=%v", out[0].Finished)
	}
}

func TestSnapshots_Details(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v2/projects/p-1/snapshots/42/details" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		io.WriteString(w, `{"id":42,"visibility":63.5,"visibilityDiff":2.5,"avgPosition":12.3,"avgPositionDiff":-0.7,"trend":null,"trendDiff":null}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	out, err := c.Snapshots.Details(t.Context(), "p-1", 42)
	if err != nil {
		t.Fatal(err)
	}
	if out.ID != 42 {
		t.Fatalf("id=%d", out.ID)
	}
	if out.Visibility == nil || *out.Visibility != 63.5 {
		t.Fatalf("visibility=%v", out.Visibility)
	}
	if out.VisibilityDiff == nil || *out.VisibilityDiff != 2.5 {
		t.Fatalf("visibilityDiff=%v", out.VisibilityDiff)
	}
	if out.AvgPosition == nil || *out.AvgPosition != 12.3 {
		t.Fatalf("avgPosition=%v", out.AvgPosition)
	}
	if out.AvgPositionDiff == nil || *out.AvgPositionDiff != -0.7 {
		t.Fatalf("avgPositionDiff=%v", out.AvgPositionDiff)
	}
	if out.Trend != nil {
		t.Fatalf("trend=%v (want nil)", out.Trend)
	}
	if out.TrendDiff != nil {
		t.Fatalf("trendDiff=%v (want nil)", out.TrendDiff)
	}
}

func TestSnapshots_AvailableFrequencies(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v2/projects/p-1/snapshots/42/available-frequencies" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		io.WriteString(w, `[0,3,5]`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	out, err := c.Snapshots.AvailableFrequencies(t.Context(), "p-1", 42)
	if err != nil {
		t.Fatal(err)
	}
	want := []Syntax{SyntaxNoQuotes, SyntaxBrackets, SyntaxBracketsQuotesExclamation}
	if len(out) != len(want) {
		t.Fatalf("len=%d want=%d", len(out), len(want))
	}
	for i := range want {
		if out[i] != want[i] {
			t.Fatalf("out[%d]=%d want %d", i, out[i], want[i])
		}
	}
}

func TestSnapshots_AvailableFrequencies_Empty(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `[]`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	out, err := c.Snapshots.AvailableFrequencies(t.Context(), "p-1", 7)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 0 {
		t.Fatalf("want empty, got %v", out)
	}
}
