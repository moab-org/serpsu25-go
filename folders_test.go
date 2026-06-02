package serpsu25

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFolders_List(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v2/Folders" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		io.WriteString(w, `[{"id":"f-1","name":"SEO","userId":"u-1"},{"id":"f-2","name":"Shared","userId":"u-2"}]`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	out, err := c.Folders.List(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 2 {
		t.Fatalf("len=%d", len(out))
	}
	if out[0].ID != "f-1" || out[0].Name != "SEO" || out[0].UserID != "u-1" {
		t.Fatalf("out[0]=%+v", out[0])
	}
	if out[1].ID != "f-2" || out[1].UserID != "u-2" {
		t.Fatalf("out[1]=%+v", out[1])
	}
}

func TestFolders_Create(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v2/Folders" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		var body CreateFolderRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if body.Name != "SEO" {
			t.Fatalf("name=%q", body.Name)
		}
		w.WriteHeader(http.StatusCreated)
		io.WriteString(w, `{"folderId":"f-1"}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	res, err := c.Folders.Create(t.Context(), CreateFolderRequest{Name: "SEO"})
	if err != nil {
		t.Fatal(err)
	}
	if res.FolderID != "f-1" {
		t.Fatalf("res=%+v", res)
	}
}

func TestFolders_Rename(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut || r.URL.Path != "/api/v2/Folders/f-1" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		var body RenameFolderRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if body.Name != "New name" {
			t.Fatalf("name=%q", body.Name)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	if err := c.Folders.Rename(t.Context(), "f-1", RenameFolderRequest{Name: "New name"}); err != nil {
		t.Fatal(err)
	}
}

func TestFolders_Delete(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete || r.URL.Path != "/api/v2/Folders/f-1" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	if err := c.Folders.Delete(t.Context(), "f-1"); err != nil {
		t.Fatal(err)
	}
}

func TestFolders_MoveProjects(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch || r.URL.Path != "/api/v2/Folders/move" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		var body MoveProjectsToFolderRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if len(body.ProjectIds) != 2 || body.ProjectIds[0] != "p-1" || body.ProjectIds[1] != "p-2" {
			t.Fatalf("projectIds=%+v", body.ProjectIds)
		}
		if body.TargetFolderID == nil || *body.TargetFolderID != "f-9" {
			t.Fatalf("targetFolderId=%v", body.TargetFolderID)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	target := "f-9"
	req := MoveProjectsToFolderRequest{ProjectIds: []string{"p-1", "p-2"}, TargetFolderID: &target}
	if err := c.Folders.MoveProjects(t.Context(), req); err != nil {
		t.Fatal(err)
	}
}

func TestFolders_MoveProjects_ToRootOmitsTarget(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var m map[string]any
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if _, present := m["targetFolderId"]; present {
			t.Fatalf("targetFolderId should be omitted for root move, got body %s", raw)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	req := MoveProjectsToFolderRequest{ProjectIds: []string{"p-1"}}
	if err := c.Folders.MoveProjects(t.Context(), req); err != nil {
		t.Fatal(err)
	}
}
