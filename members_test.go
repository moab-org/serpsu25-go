package serpsu25

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMembers_List(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v2/projects/p-1/members" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		io.WriteString(w, `{"projectName":"My project","members":[`+
			`{"userId":"u-owner","email":"OWNER@EXAMPLE.COM","isOwner":true,"allowView":true,"allowEdit":true,"allowCheckPositions":true,"allowSharing":true},`+
			`{"userId":"u-2","email":"VIEWER@EXAMPLE.COM","isOwner":false,"allowView":true,"allowEdit":false,"allowCheckPositions":false,"allowSharing":false}`+
			`]}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	out, err := c.Members.List(t.Context(), "p-1")
	if err != nil {
		t.Fatal(err)
	}
	if out.ProjectName != "My project" {
		t.Fatalf("projectName=%q", out.ProjectName)
	}
	if len(out.Members) != 2 {
		t.Fatalf("len=%d", len(out.Members))
	}
	owner := out.Members[0]
	if owner.UserID != "u-owner" || owner.Email != "OWNER@EXAMPLE.COM" || !owner.IsOwner ||
		!owner.AllowView || !owner.AllowEdit || !owner.AllowCheckPositions || !owner.AllowSharing {
		t.Fatalf("owner=%+v", owner)
	}
	viewer := out.Members[1]
	if viewer.UserID != "u-2" || viewer.IsOwner || !viewer.AllowView ||
		viewer.AllowEdit || viewer.AllowCheckPositions || viewer.AllowSharing {
		t.Fatalf("viewer=%+v", viewer)
	}
}

func TestMembers_Add(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v2/projects/p-1/members" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		var body AddMemberRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if body.UserID != "u-3" || !body.AllowView || !body.AllowEdit ||
			body.AllowCheckPositions || body.AllowSharing {
			t.Fatalf("body=%+v", body)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	req := AddMemberRequest{UserID: "u-3", AllowView: true, AllowEdit: true}
	if err := c.Members.Add(t.Context(), "p-1", req); err != nil {
		t.Fatal(err)
	}
}

func TestMembers_Update(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut || r.URL.Path != "/api/v2/projects/p-1/members/u-3" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		var body UpdateMemberRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if !body.AllowView || !body.AllowEdit || !body.AllowCheckPositions || body.AllowSharing {
			t.Fatalf("body=%+v", body)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	req := UpdateMemberRequest{AllowView: true, AllowEdit: true, AllowCheckPositions: true}
	if err := c.Members.Update(t.Context(), "p-1", "u-3", req); err != nil {
		t.Fatal(err)
	}
}

func TestMembers_Remove(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete || r.URL.Path != "/api/v2/projects/p-1/members/u-3" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	if err := c.Members.Remove(t.Context(), "p-1", "u-3"); err != nil {
		t.Fatal(err)
	}
}
