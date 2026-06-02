package serpsu25

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCharts_Circle(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v2/projects/p-1/charts/circle" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		q := r.URL.Query()
		if got := q.Get("subCheckId"); got != "42" {
			t.Fatalf("subCheckId=%q", got)
		}
		if got := q.Get("paramId"); got != "par-9" {
			t.Fatalf("paramId=%q", got)
		}
		io.WriteString(w, `{"top1_3":10.5,"top1_5":20,"top1_10":35.25,"top11_30":15,"top31_50":5,"top51_100":4.25,"topBeyond100":10}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	out, err := c.Charts.Circle(t.Context(), "p-1", 42, "par-9")
	if err != nil {
		t.Fatal(err)
	}
	if out.Top1_3 != 10.5 {
		t.Fatalf("top1_3=%v", out.Top1_3)
	}
	if out.Top1_5 != 20 {
		t.Fatalf("top1_5=%v", out.Top1_5)
	}
	if out.Top1_10 != 35.25 {
		t.Fatalf("top1_10=%v", out.Top1_10)
	}
	if out.Top11_30 != 15 || out.Top31_50 != 5 || out.Top51_100 != 4.25 {
		t.Fatalf("buckets=%+v", out)
	}
	if out.TopBeyond100 != 10 {
		t.Fatalf("topBeyond100=%v", out.TopBeyond100)
	}
}

func TestCharts_TopPercent(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v2/projects/p-1/charts/top-percent" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		q := r.URL.Query()
		if got := q.Get("paramId"); got != "par-9" {
			t.Fatalf("paramId=%q", got)
		}
		if got := q.Get("dateFrom"); got != "2026-05-01T00:00:00Z" {
			t.Fatalf("dateFrom=%q", got)
		}
		if got := q.Get("dateTo"); got != "2026-05-31T00:00:00Z" {
			t.Fatalf("dateTo=%q", got)
		}
		io.WriteString(w, `{"top1_3":[{"date":"2026-05-01T10:05:00Z","value":12.5}],"top1_10":[],"top11_30":[],"top31_50":[],"top51_100":[],"topBeyond100":[]}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	from := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 5, 31, 0, 0, 0, 0, time.UTC)
	out, err := c.Charts.TopPercent(t.Context(), "p-1", ChartQuery{ParamID: "par-9", DateFrom: &from, DateTo: &to})
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Top1_3) != 1 {
		t.Fatalf("top1_3 len=%d", len(out.Top1_3))
	}
	if out.Top1_3[0].Value != 12.5 {
		t.Fatalf("value=%v", out.Top1_3[0].Value)
	}
	wantDate := time.Date(2026, 5, 1, 10, 5, 0, 0, time.UTC)
	if !out.Top1_3[0].Date.Time().Equal(wantDate) {
		t.Fatalf("date=%v", out.Top1_3[0].Date)
	}
	if out.Top1_10 == nil || len(out.Top1_10) != 0 {
		t.Fatalf("top1_10=%v", out.Top1_10)
	}
}

func TestCharts_TopAbs(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v2/projects/p-1/charts/top-abs" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		if got := r.URL.Query().Get("paramId"); got != "par-9" {
			t.Fatalf("paramId=%q", got)
		}
		io.WriteString(w, `{"top1_3":[{"date":"2026-05-01T10:05:00Z","value":7}],"top1_10":[],"top11_30":[],"top31_50":[],"top51_100":[],"topBeyond100":[]}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	out, err := c.Charts.TopAbs(t.Context(), "p-1", ChartQuery{ParamID: "par-9"})
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Top1_3) != 1 || out.Top1_3[0].Value != 7 {
		t.Fatalf("top1_3=%+v", out.Top1_3)
	}
}

func TestCharts_TopAbs_NoDates(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Has("dateFrom") || q.Has("dateTo") {
			t.Fatalf("unexpected date params: %v", q)
		}
		io.WriteString(w, `{"top1_3":[],"top1_10":[],"top11_30":[],"top31_50":[],"top51_100":[],"topBeyond100":[]}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	if _, err := c.Charts.TopAbs(t.Context(), "p-1", ChartQuery{ParamID: "par-9"}); err != nil {
		t.Fatal(err)
	}
}

func TestCharts_Visibility(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v2/projects/p-1/charts/visibility" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		if got := r.URL.Query().Get("paramId"); got != "par-9" {
			t.Fatalf("paramId=%q", got)
		}
		io.WriteString(w, `{"series":[{"date":"2026-05-01T10:05:00Z","value":63.5},{"date":"2026-05-02T10:05:00Z","value":64}]}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	out, err := c.Charts.Visibility(t.Context(), "p-1", ChartQuery{ParamID: "par-9"})
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Series) != 2 {
		t.Fatalf("series len=%d", len(out.Series))
	}
	if out.Series[0].Value != 63.5 {
		t.Fatalf("value=%v", out.Series[0].Value)
	}
}

func TestCharts_AvgPositions(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v2/projects/p-1/charts/avg-positions" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		if got := r.URL.Query().Get("paramId"); got != "par-9" {
			t.Fatalf("paramId=%q", got)
		}
		io.WriteString(w, `{"series":[{"date":"2026-05-01T10:05:00Z","value":12.3}]}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	out, err := c.Charts.AvgPositions(t.Context(), "p-1", ChartQuery{ParamID: "par-9"})
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Series) != 1 || out.Series[0].Value != 12.3 {
		t.Fatalf("series=%+v", out.Series)
	}
}
