package serpsu25

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClient_Do_SetsAuthAndDecodes(t *testing.T) {
	var gotKey, gotPath, gotPublic string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotKey = r.Header.Get("X-ClientId")
		gotPath = r.URL.Path
		gotPublic = r.Header.Get("X-Public-Mode")
		io.WriteString(w, `{"name":"ok"}`)
	}))
	defer srv.Close()

	c := NewClient("secret", WithBaseURL(srv.URL), WithPublicMode())
	var out struct {
		Name string `json:"name"`
	}
	if err := c.do(t.Context(), http.MethodGet, "/projects/x", nil, nil, &out); err != nil {
		t.Fatal(err)
	}
	if gotKey != "secret" || gotPath != "/api/v2/projects/x" || gotPublic != "true" || out.Name != "ok" {
		t.Fatalf("key=%q path=%q public=%q name=%q", gotKey, gotPath, gotPublic, out.Name)
	}
}

func TestClient_Do_204NoBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()
	c := NewClient("k", WithBaseURL(srv.URL))
	if err := c.do(t.Context(), http.MethodDelete, "/x", nil, nil, nil); err != nil {
		t.Fatal(err)
	}
}
