package serpsu25

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestUsers_Info(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v2/Users/info" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		io.WriteString(w, `{"id":"u-1","email":"a@b.c"}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	out, err := c.Users.Info(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if out.ID != "u-1" {
		t.Fatalf("id=%q", out.ID)
	}
	if out.Email == nil || *out.Email != "a@b.c" {
		t.Fatalf("email=%v", out.Email)
	}
}

func TestUsers_Info_NullEmail(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"id":"u-1","email":null}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	out, err := c.Users.Info(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if out.Email != nil {
		t.Fatalf("email should be nil, got %v", *out.Email)
	}
}

func TestUsers_ByEmail(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v2/Users/email/user+tag@example.com" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		io.WriteString(w, `{"id":"u-9","email":"user+tag@example.com"}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	out, err := c.Users.ByEmail(t.Context(), "user+tag@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if out.ID != "u-9" || out.Email == nil || *out.Email != "user+tag@example.com" {
		t.Fatalf("out=%+v", out)
	}
}

func TestUsers_Invite(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v2/Users/invite" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		var body InviteRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if body.Email != "invitee@example.com" {
			t.Fatalf("email=%q", body.Email)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	if err := c.Users.Invite(t.Context(), InviteRequest{Email: "invitee@example.com"}); err != nil {
		t.Fatal(err)
	}
}

func TestUsers_Me(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v2/Users/me" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		io.WriteString(w, `{"id":"u-1","email":"a@b.c","isAdmin":true,"apiKey":"key-123","createdAt":"2026-01-02T03:04:05Z"}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	out, err := c.Users.Me(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if out.ID != "u-1" || out.Email != "a@b.c" || !out.IsAdmin || out.APIKey != "key-123" {
		t.Fatalf("out=%+v", out)
	}
	want := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	if !out.CreatedAt.Time().Equal(want) {
		t.Fatalf("createdAt=%v want %v", out.CreatedAt, want)
	}
}

func TestUsers_ChangePassword(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch || r.URL.Path != "/api/v2/Users/me/password" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		var body ChangePasswordRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if body.CurrentPassword != "Old#1234" || body.NewPassword != "New#5678" {
			t.Fatalf("body=%+v", body)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	req := ChangePasswordRequest{CurrentPassword: "Old#1234", NewPassword: "New#5678"}
	if err := c.Users.ChangePassword(t.Context(), req); err != nil {
		t.Fatal(err)
	}
}

func TestUsers_RegenerateAPIKey(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch || r.URL.Path != "/api/v2/Users/me/api-key" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "text/plain")
		io.WriteString(w, "11111111-2222-3333-4444-555555555555")
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	key, err := c.Users.RegenerateAPIKey(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if key != "11111111-2222-3333-4444-555555555555" {
		t.Fatalf("key=%q", key)
	}
}

func TestUsers_RegenerateAPIKey_JSONQuotedString(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `"abc-def"`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	key, err := c.Users.RegenerateAPIKey(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if key != "abc-def" {
		t.Fatalf("key=%q", key)
	}
}
