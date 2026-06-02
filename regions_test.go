package serpsu25

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRegions_Search(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v2/regions" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("search") != "Moscow" {
			t.Fatalf("search=%q", q.Get("search"))
		}
		if q.Get("searchSystem") != "1" {
			t.Fatalf("searchSystem=%q", q.Get("searchSystem"))
		}
		io.WriteString(w, `[{"name":"Moscow","code":"213"},{"name":"Moscow region","code":"1"}]`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	out, err := c.Regions.Search(t.Context(), WithRegionSearch("Moscow"), WithRegionSearchSystem(SearchSystemGoogle))
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 2 {
		t.Fatalf("len=%d", len(out))
	}
	if out[0].Name != "Moscow" || out[0].Code != "213" {
		t.Fatalf("out[0]=%+v", out[0])
	}
	if out[1].Name != "Moscow region" || out[1].Code != "1" {
		t.Fatalf("out[1]=%+v", out[1])
	}
}

func TestRegions_Search_NoOptions_OmitsQuery(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if _, ok := q["searchSystem"]; ok {
			t.Fatalf("searchSystem should be absent (server defaults to Yandex), got %q", q.Get("searchSystem"))
		}
		if _, ok := q["search"]; ok {
			t.Fatalf("search should be absent, got %q", q.Get("search"))
		}
		io.WriteString(w, `[]`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	out, err := c.Regions.Search(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 0 {
		t.Fatalf("len=%d", len(out))
	}
}

func TestRegions_Search_ExplicitYandexZeroNotDropped(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("searchSystem"); got != "0" {
			t.Fatalf("searchSystem=%q, want 0 sent explicitly", got)
		}
		io.WriteString(w, `[]`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	if _, err := c.Regions.Search(t.Context(), WithRegionSearchSystem(SearchSystemYandex)); err != nil {
		t.Fatal(err)
	}
}

func TestRegions_ByIDs(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v2/regions/list" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		var body GetRegionsRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if len(body.Ids) != 2 || body.Ids[0] != "r-1" || body.Ids[1] != "r-2" {
			t.Fatalf("ids=%v", body.Ids)
		}
		io.WriteString(w, `[{"id":"r-1","name":"Moscow"},{"id":"r-2","name":"Kazan"}]`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	out, err := c.Regions.ByIDs(t.Context(), GetRegionsRequest{Ids: []string{"r-1", "r-2"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 2 {
		t.Fatalf("len=%d", len(out))
	}
	if out[0].ID != "r-1" || out[0].Name != "Moscow" {
		t.Fatalf("out[0]=%+v", out[0])
	}
	if out[1].ID != "r-2" || out[1].Name != "Kazan" {
		t.Fatalf("out[1]=%+v", out[1])
	}
}

func TestRegions_Sync(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v2/regions/sync" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		var body SyncRegionRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if body.Name != "Moscow" || body.Code != "213" || body.SearchSystem != SearchSystemGoogle {
			t.Fatalf("body=%+v", body)
		}
		io.WriteString(w, `{"id":"reg-42"}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	out, err := c.Regions.Sync(t.Context(), SyncRegionRequest{
		Name:         "Moscow",
		Code:         "213",
		SearchSystem: SearchSystemGoogle,
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.ID != "reg-42" {
		t.Fatalf("id=%q", out.ID)
	}
}

func TestRegions_Sync_SearchSystemSerializedAsInt(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var m map[string]any
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if got, ok := m["searchSystem"].(float64); !ok || got != 1 {
			t.Fatalf("searchSystem on wire = %v (want 1)", m["searchSystem"])
		}
		io.WriteString(w, `{"id":"reg-1"}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	_, err := c.Regions.Sync(t.Context(), SyncRegionRequest{Name: "X", Code: "1", SearchSystem: SearchSystemGoogle})
	if err != nil {
		t.Fatal(err)
	}
}
