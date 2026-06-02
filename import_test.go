package serpsu25

import (
	"encoding/json"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func readUploadedFile(t *testing.T, r *http.Request) (field, fileName, content string) {
	t.Helper()
	ct := r.Header.Get("Content-Type")
	mt, params, err := mime.ParseMediaType(ct)
	if err != nil || !strings.HasPrefix(mt, "multipart/") {
		t.Fatalf("content-type=%q err=%v", ct, err)
	}
	mr := multipart.NewReader(r.Body, params["boundary"])
	part, err := mr.NextPart()
	if err != nil {
		t.Fatalf("next part: %v", err)
	}
	body, _ := io.ReadAll(part)
	return part.FormName(), part.FileName(), string(body)
}

func TestImport_Active(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v2/projects/p-1/phrases/import/active" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		io.WriteString(w, `{"fileName":"keys.xlsx","summary":{"totalProcessed":10,"toAdd":4,"toDelete":1,"toUpdate":2,"toRestored":0,"unchanged":3,"invalidCount":0,"historyDateCount":2,"historyDateFrom":"2026-05-01T00:00:00Z","historyDateTo":"2026-05-31T00:00:00Z"}}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	out, err := c.Import.Active(t.Context(), "p-1")
	if err != nil {
		t.Fatal(err)
	}
	if out.FileName == nil || *out.FileName != "keys.xlsx" {
		t.Fatalf("fileName=%v", out.FileName)
	}
	if out.Summary == nil || out.Summary.TotalProcessed != 10 || out.Summary.ToAdd != 4 || out.Summary.HistoryDateCount != 2 {
		t.Fatalf("summary=%+v", out.Summary)
	}
	if out.Summary.HistoryDateFrom == nil || out.Summary.HistoryDateTo == nil {
		t.Fatalf("history dates: %v %v", out.Summary.HistoryDateFrom, out.Summary.HistoryDateTo)
	}
}

func TestImport_Active_None(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"fileName":null,"summary":null}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	out, err := c.Import.Active(t.Context(), "p-1")
	if err != nil {
		t.Fatal(err)
	}
	if out.FileName != nil || out.Summary != nil {
		t.Fatalf("want empty, got %+v", out)
	}
}

func TestImport_UploadFile(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v2/projects/p-1/phrases/import/upload/file" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		field, name, content := readUploadedFile(t, r)
		if field != "file" || name != "keys.xlsx" || content != "XLSXDATA" {
			t.Fatalf("field=%q name=%q content=%q", field, name, content)
		}
		io.WriteString(w, `{"totalProcessed":5,"toAdd":5,"toDelete":0,"toUpdate":0,"toRestored":0,"unchanged":0,"invalidCount":0,"historyDateCount":0}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	out, err := c.Import.UploadFile(t.Context(), "p-1", "keys.xlsx", strings.NewReader("XLSXDATA"))
	if err != nil {
		t.Fatal(err)
	}
	if out.TotalProcessed != 5 || out.ToAdd != 5 {
		t.Fatalf("summary=%+v", out)
	}
}

func TestImport_UploadExcel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v2/projects/p-1/phrases/import/upload/excel" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		field, name, content := readUploadedFile(t, r)
		if field != "file" || name != "keys.xlsx" || content != "XLSX" {
			t.Fatalf("field=%q name=%q content=%q", field, name, content)
		}
		io.WriteString(w, `{"totalProcessed":3,"toAdd":1,"toDelete":0,"toUpdate":1,"toRestored":0,"unchanged":1,"invalidCount":0,"historyDateCount":0}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	out, err := c.Import.UploadExcel(t.Context(), "p-1", "keys.xlsx", strings.NewReader("XLSX"))
	if err != nil {
		t.Fatal(err)
	}
	if out.TotalProcessed != 3 || out.ToUpdate != 1 {
		t.Fatalf("summary=%+v", out)
	}
}

func TestImport_UploadTopvisor(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v2/projects/p-1/phrases/import/upload/topvisor" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		field, name, content := readUploadedFile(t, r)
		if field != "file" || name != "tv.xlsx" || content != "TV" {
			t.Fatalf("field=%q name=%q content=%q", field, name, content)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	if err := c.Import.UploadTopvisor(t.Context(), "p-1", "tv.xlsx", strings.NewReader("TV")); err != nil {
		t.Fatal(err)
	}
}

func TestImport_Diff(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v2/projects/p-1/phrases/import/diff" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		var body ImportDiffRequest
		json.NewDecoder(r.Body).Decode(&body)
		if body.FileName != "keys.xlsx" || body.Page != 2 || body.PageSize != 25 {
			t.Fatalf("body=%+v", body)
		}
		if len(body.Statuses) != 1 || body.Statuses[0] != ImportChangeAdded {
			t.Fatalf("statuses=%v", body.Statuses)
		}
		io.WriteString(w, `{"items":[{"phraseId":null,"phrase":"new phrase","status":1,"tag":{"oldValue":null,"newValue":"t","isChanged":true},"targetUrl":{"oldValue":null,"newValue":null,"isChanged":false},"group":{"oldValue":"g1","newValue":"g2","isChanged":true}}],"totalCount":1}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	out, err := c.Import.Diff(t.Context(), "p-1", ImportDiffRequest{
		Page:     2,
		PageSize: 25,
		FileName: "keys.xlsx",
		Statuses: []ImportChangeType{ImportChangeAdded},
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.TotalCount != 1 || len(out.Items) != 1 {
		t.Fatalf("out=%+v", out)
	}
	row := out.Items[0]
	if row.PhraseID != nil || row.Phrase != "new phrase" || ImportChangeType(row.Status) != ImportChangeAdded {
		t.Fatalf("row=%+v", row)
	}
	if !row.Tag.IsChanged || row.Tag.NewValue == nil || *row.Tag.NewValue != "t" {
		t.Fatalf("tag=%+v", row.Tag)
	}
	if row.TargetURL.IsChanged {
		t.Fatalf("targetUrl=%+v", row.TargetURL)
	}
	if !row.Group.IsChanged || row.Group.OldValue == nil || *row.Group.OldValue != "g1" {
		t.Fatalf("group=%+v", row.Group)
	}
}

func TestImport_Apply(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v2/projects/p-1/phrases/import/apply" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		var body ImportFileRequest
		json.NewDecoder(r.Body).Decode(&body)
		if body.FileName != "keys.xlsx" || body.TargetProjectParamID == nil || *body.TargetProjectParamID != "param-1" {
			t.Fatalf("body=%+v", body)
		}
		io.WriteString(w, `"applied"`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	param := "param-1"
	res, err := c.Import.Apply(t.Context(), "p-1", ImportFileRequest{FileName: "keys.xlsx", TargetProjectParamID: &param})
	if err != nil {
		t.Fatal(err)
	}
	if res != "applied" {
		t.Fatalf("res=%q", res)
	}
}

func TestImport_Append(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v2/projects/p-1/phrases/import/append" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		var body AddPhrasesRequest
		json.NewDecoder(r.Body).Decode(&body)
		if len(body.Lines) != 2 || body.Lines[0] != "a" || body.Lines[1] != "b" {
			t.Fatalf("lines=%v", body.Lines)
		}
		io.WriteString(w, `{"added":2}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	out, err := c.Import.Append(t.Context(), "p-1", AddPhrasesRequest{Lines: []string{"a", "b"}})
	if err != nil {
		t.Fatal(err)
	}
	if out.Added != 2 {
		t.Fatalf("added=%d", out.Added)
	}
}

func TestImport_PromoteToManual(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v2/projects/p-1/phrases/import/promote-to-manual" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		var body ImportFileRequest
		json.NewDecoder(r.Body).Decode(&body)
		if body.FileName != "keys.xlsx" {
			t.Fatalf("body=%+v", body)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	if err := c.Import.PromoteToManual(t.Context(), "p-1", ImportFileRequest{FileName: "keys.xlsx"}); err != nil {
		t.Fatal(err)
	}
}

func TestImport_AddManual(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v2/projects/p-1/phrases/import" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		var body AddPhrasesRequest
		json.NewDecoder(r.Body).Decode(&body)
		if len(body.Lines) != 1 || body.Lines[0] != "x" {
			t.Fatalf("lines=%v", body.Lines)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	if err := c.Import.AddManual(t.Context(), "p-1", AddPhrasesRequest{Lines: []string{"x"}}); err != nil {
		t.Fatal(err)
	}
}

func TestImport_UploadedLines(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v2/projects/p-1/phrases/import/uploaded-lines" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("pageNo") != "2" || q.Get("pageSize") != "20" || q.Get("search") != "shoes" || q.Get("status") != "1" {
			t.Fatalf("query=%v", q)
		}
		io.WriteString(w, `{"phrases":[{"id":42,"userId":"u-1","projectId":"p-1","fileName":"p-1","phrase":"red shoes","tag":"t","targetUrl":"https://x.tld","group":"g","status":1,"createdAt":"2026-05-01T10:00:00Z","phraseId":7,"history":[]}],"filteredCount":1}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	status := PhraseStatusExists
	out, err := c.Import.UploadedLines(t.Context(), "p-1", UploadedLinesQuery{
		PageNo:   2,
		PageSize: 20,
		Search:   "shoes",
		Status:   &status,
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.FilteredCount != 1 || len(out.Phrases) != 1 {
		t.Fatalf("out=%+v", out)
	}
	line := out.Phrases[0]
	if line.ID != 42 || line.Phrase != "red shoes" || line.Status != PhraseStatusExists {
		t.Fatalf("line=%+v", line)
	}
	if line.PhraseID == nil || *line.PhraseID != 7 {
		t.Fatalf("phraseId=%v", line.PhraseID)
	}
}

func TestImport_Cancel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete || r.URL.Path != "/api/v2/projects/p-1/phrases/import" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		var body CancelImportRequest
		json.NewDecoder(r.Body).Decode(&body)
		if body.FileName != "keys.xlsx" {
			t.Fatalf("body=%+v", body)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	if err := c.Import.Cancel(t.Context(), "p-1", CancelImportRequest{FileName: "keys.xlsx"}); err != nil {
		t.Fatal(err)
	}
}

func TestImport_UpdateUploadedLine(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut || r.URL.Path != "/api/v2/projects/p-1/phrases/import/uploaded-lines" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		var body UploadedLine
		json.NewDecoder(r.Body).Decode(&body)
		if body.ID != 42 || body.Phrase != "red shoes" {
			t.Fatalf("body=%+v", body)
		}
		if body.Tag == nil || *body.Tag != "t2" {
			t.Fatalf("tag=%v", body.Tag)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	tag := "t2"
	line := UploadedLine{ID: 42, Phrase: "red shoes", Tag: &tag}
	if err := c.Import.UpdateUploadedLine(t.Context(), "p-1", line); err != nil {
		t.Fatal(err)
	}
}

func TestImport_DeleteUploadedLines(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete || r.URL.Path != "/api/v2/projects/p-1/phrases/import/uploaded-lines" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		var ids []int
		json.NewDecoder(r.Body).Decode(&ids)
		if len(ids) != 3 || ids[0] != 1 || ids[2] != 3 {
			t.Fatalf("ids=%v", ids)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	if err := c.Import.DeleteUploadedLines(t.Context(), "p-1", []int{1, 2, 3}); err != nil {
		t.Fatal(err)
	}
}
