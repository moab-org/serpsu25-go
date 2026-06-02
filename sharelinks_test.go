package serpsu25

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestShareLinks_Get(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v2/projects/p-1/share/link" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		if r.URL.RawQuery != "" {
			t.Fatalf("unexpected query: %q", r.URL.RawQuery)
		}
		io.WriteString(w, `{"shortUrl":"https://s.serp.su/abc","isPublic":true}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	out, err := c.ShareLinks.Get(t.Context(), "p-1")
	if err != nil {
		t.Fatal(err)
	}
	if out.ShortURL != "https://s.serp.su/abc" || !out.IsPublic {
		t.Fatalf("out=%+v", out)
	}
}

func TestShareLinks_Get_NotPublic(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"shortUrl":"","isPublic":false}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	out, err := c.ShareLinks.Get(t.Context(), "p-1")
	if err != nil {
		t.Fatal(err)
	}
	if out.ShortURL != "" || out.IsPublic {
		t.Fatalf("out=%+v", out)
	}
}

func TestShareLinks_Enable(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v2/projects/p-1/share/link" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		if len(body) != 0 {
			t.Fatalf("expected empty body, got %q", body)
		}
		io.WriteString(w, `{"shortUrl":"https://s.serp.su/xyz","isPublic":true}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	out, err := c.ShareLinks.Enable(t.Context(), "p-1")
	if err != nil {
		t.Fatal(err)
	}
	if out.ShortURL != "https://s.serp.su/xyz" || !out.IsPublic {
		t.Fatalf("out=%+v", out)
	}
}

func TestShareLinks_Disable(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete || r.URL.Path != "/api/v2/projects/p-1/share/link" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	if err := c.ShareLinks.Disable(t.Context(), "p-1"); err != nil {
		t.Fatal(err)
	}
}
