package serpsu25

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTransfer_Initiate(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v2/projects/p-1/transfer" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		if r.URL.RawQuery != "" {
			t.Fatalf("unexpected query: %q", r.URL.RawQuery)
		}
		var body TransferRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if body.Email != "new@owner.test" {
			t.Fatalf("email=%q", body.Email)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	if err := c.Transfer.Initiate(t.Context(), "p-1", TransferRequest{Email: "new@owner.test"}); err != nil {
		t.Fatal(err)
	}
}

func TestTransfer_Status(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v2/projects/p-1/transfer/status" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		if got := r.URL.Query().Get("token"); got != "abc123" {
			t.Fatalf("token=%q", got)
		}
		io.WriteString(w, `{"targetEmail":"new@owner.test","status":"Pending","expiresAt":"2026-06-03T10:00:00Z","projectName":"My Project","ownerEmail":"old@owner.test"}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	out, err := c.Transfer.Status(t.Context(), "p-1", "abc123")
	if err != nil {
		t.Fatal(err)
	}
	if out.TargetEmail != "new@owner.test" || out.Status != "Pending" || out.ProjectName != "My Project" || out.OwnerEmail != "old@owner.test" {
		t.Fatalf("out=%+v", out)
	}
	if out.ExpiresAt == nil || out.ExpiresAt.Time().UTC().Format("2006-01-02T15:04:05Z") != "2026-06-03T10:00:00Z" {
		t.Fatalf("expiresAt=%v", out.ExpiresAt)
	}
}

func TestTransfer_Confirm(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v2/projects/p-1/transfer/confirm" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		var body ConfirmTransferRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if body.Token != "abc123" {
			t.Fatalf("token=%q", body.Token)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	if err := c.Transfer.Confirm(t.Context(), "p-1", ConfirmTransferRequest{Token: "abc123"}); err != nil {
		t.Fatal(err)
	}
}

func TestTransfer_Cancel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v2/projects/p-1/transfer/cancel" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		if len(body) != 0 {
			t.Fatalf("expected empty body, got %q", body)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	if err := c.Transfer.Cancel(t.Context(), "p-1"); err != nil {
		t.Fatal(err)
	}
}

func TestTransfer_Active(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v2/projects/p-1/transfer/active" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		io.WriteString(w, `{"targetEmail":"new@owner.test","status":"Pending","expiresAt":"2026-06-03T10:00:00Z","projectName":"My Project","ownerEmail":"old@owner.test"}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	out, err := c.Transfer.Active(t.Context(), "p-1")
	if err != nil {
		t.Fatal(err)
	}
	if out == nil {
		t.Fatal("expected an active transfer, got nil")
	}
	if out.TargetEmail != "new@owner.test" || out.Status != "Pending" {
		t.Fatalf("out=%+v", out)
	}
}

func TestTransfer_Active_NoneReturns204(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	out, err := c.Transfer.Active(t.Context(), "p-1")
	if err != nil {
		t.Fatal(err)
	}
	if out != nil {
		t.Fatalf("expected nil on 204, got %+v", out)
	}
}
