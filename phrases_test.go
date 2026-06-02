package serpsu25

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"
)

func TestPhrases_RelevantHistory(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v2/projects/p-1/phrases/42/relevant-history" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		if got := r.URL.Query().Get("searchParameterId"); got != "sp-9" {
			t.Fatalf("searchParameterId=%q", got)
		}
		io.WriteString(w, `{
			"phraseId": 42,
			"phrase": "buy widgets",
			"targetUrl": "https://example.com/widgets",
			"history": [
				{"relevantUrl": "https://example.com/a", "position": 3, "date": "2026-05-01T00:00:00"},
				{"relevantUrl": "https://example.com/b", "position": 5, "date": "2026-05-02T00:00:00"}
			],
			"totalCount": 2
		}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	out, err := c.Phrases.RelevantHistory(t.Context(), "p-1", 42, "sp-9", nil)
	if err != nil {
		t.Fatal(err)
	}
	if out.PhraseID != 42 || out.Phrase == nil || *out.Phrase != "buy widgets" {
		t.Fatalf("out=%+v", out)
	}
	if out.TargetURL == nil || *out.TargetURL != "https://example.com/widgets" {
		t.Fatalf("targetUrl=%v", out.TargetURL)
	}
	if out.TotalCount != 2 || len(out.History) != 2 {
		t.Fatalf("totalCount=%d history=%d", out.TotalCount, len(out.History))
	}
	h0 := out.History[0]
	if h0.RelevantURL == nil || *h0.RelevantURL != "https://example.com/a" || h0.Position != 3 {
		t.Fatalf("history[0]=%+v", h0)
	}
	if h0.Date == nil {
		t.Fatalf("history[0].Date should be set for single-point variant")
	}
	if h0.DateFrom != nil || h0.DateTo != nil {
		t.Fatalf("history[0] period fields should be nil for single-point variant")
	}
}

func TestPhrases_RelevantHistory_PeriodVariant(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{
			"phraseId": 7,
			"history": [
				{"relevantUrl": "https://example.com/a", "position": 2, "dateFrom": "2026-05-01T00:00:00", "dateTo": "2026-05-05T00:00:00"}
			],
			"totalCount": 1
		}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	out, err := c.Phrases.RelevantHistory(t.Context(), "p-1", 7, "sp-9", nil)
	if err != nil {
		t.Fatal(err)
	}
	if out.PhraseID != 7 || out.Phrase != nil || out.TargetURL != nil {
		t.Fatalf("out=%+v", out)
	}
	if len(out.History) != 1 {
		t.Fatalf("history=%d", len(out.History))
	}
	h := out.History[0]
	if h.Date != nil {
		t.Fatalf("period variant should not carry date, got %v", h.Date)
	}
	if h.DateFrom == nil || h.DateTo == nil {
		t.Fatalf("period variant should carry dateFrom/dateTo, got %+v", h)
	}
}

func TestPhrases_RelevantHistory_Options(t *testing.T) {
	var q url.Values
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q = r.URL.Query()
		io.WriteString(w, `{"phraseId":7,"history":[],"totalCount":0}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	from := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 5, 31, 0, 0, 0, 0, time.UTC)
	page, size, hide := 2, 25, true
	_, err := c.Phrases.RelevantHistory(t.Context(), "p-1", 7, "sp-9", &RelevantHistoryOptions{
		DateFrom: &from, DateTo: &to, Page: &page, PageSize: &size, HideDuplicates: &hide,
	})
	if err != nil {
		t.Fatal(err)
	}
	if q.Get("searchParameterId") != "sp-9" {
		t.Fatalf("searchParameterId=%q", q.Get("searchParameterId"))
	}
	if q.Get("dateFrom") != from.Format(time.RFC3339) || q.Get("dateTo") != to.Format(time.RFC3339) {
		t.Fatalf("dateFrom=%q dateTo=%q", q.Get("dateFrom"), q.Get("dateTo"))
	}
	if q.Get("page") != "2" || q.Get("pageSize") != "25" || q.Get("hideDuplicates") != "true" {
		t.Fatalf("page=%q pageSize=%q hideDuplicates=%q", q.Get("page"), q.Get("pageSize"), q.Get("hideDuplicates"))
	}
}

func TestPhrases_RelevantHistory_NilOptions_OnlyRequiredParam(t *testing.T) {
	var q url.Values
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q = r.URL.Query()
		io.WriteString(w, `{"phraseId":7,"history":[],"totalCount":0}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	if _, err := c.Phrases.RelevantHistory(t.Context(), "p-1", 7, "sp-9", nil); err != nil {
		t.Fatal(err)
	}
	if len(q) != 1 || q.Get("searchParameterId") != "sp-9" {
		t.Fatalf("expected only searchParameterId, got %v", q)
	}
}

func TestPhrases_Export(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v2/projects/p-1/phrases/export" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		io.WriteString(w, `{"url":"https://minio.example/exports/p-1/file.xlsx?sig=abc"}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	out, err := c.Phrases.Export(t.Context(), "p-1")
	if err != nil {
		t.Fatal(err)
	}
	if out.URL != "https://minio.example/exports/p-1/file.xlsx?sig=abc" {
		t.Fatalf("url=%q", out.URL)
	}
}

func TestPhrases_Delete(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete || r.URL.Path != "/api/v2/projects/p-1/phrases" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		var body RemovePhrasesRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if len(body.PhrasesIds) != 3 || body.PhrasesIds[0] != 1 || body.PhrasesIds[2] != 9 {
			t.Fatalf("phrasesIds=%+v", body.PhrasesIds)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	req := RemovePhrasesRequest{PhrasesIds: []int{1, 4, 9}}
	if err := c.Phrases.Delete(t.Context(), "p-1", req); err != nil {
		t.Fatal(err)
	}
}

func TestPhrases_Delete_JSONKeyIsPhrasesIds(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var m map[string]json.RawMessage
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if _, ok := m["phrasesIds"]; !ok {
			t.Fatalf("expected JSON key 'phrasesIds', got body %s", raw)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	if err := c.Phrases.Delete(t.Context(), "p-1", RemovePhrasesRequest{PhrasesIds: []int{1}}); err != nil {
		t.Fatal(err)
	}
}

func TestPhrases_Update(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut || r.URL.Path != "/api/v2/projects/p-1/phrases/42" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		var body UpdatePhraseRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if body.Tag == nil || *body.Tag != "brand" {
			t.Fatalf("tag=%v", body.Tag)
		}
		if body.TargetURL == nil || *body.TargetURL != "https://example.com/x" {
			t.Fatalf("targetUrl=%v", body.TargetURL)
		}
		if body.Group == nil || *body.Group != "Main" {
			t.Fatalf("group=%v", body.Group)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	tag, target, group := "brand", "https://example.com/x", "Main"
	req := UpdatePhraseRequest{Tag: &tag, TargetURL: &target, Group: &group}
	if err := c.Phrases.Update(t.Context(), "p-1", 42, req); err != nil {
		t.Fatal(err)
	}
}
