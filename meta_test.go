package serpsu25

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMeta_Get(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v2/projects/p-1/meta" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		io.WriteString(w, `{
			"id":"p-1","name":"Site","url":"https://site.tld",
			"jobStatus":4,"progress":12,
			"queuePosition":3,"queuedSince":"2026-06-01T10:00:00Z",
			"source":1,"startedAt":"2026-06-01T10:05:00Z","totalRunSeconds":42,
			"searchParameters":[{"id":"sp-1","regionId":"r-1","regionName":"Москва","device":1,"searchSystem":0,"top":100,"isEnabled":true,"language":1,"searchDomainType":0}],
			"activeSearchParameterId":"sp-1",
			"userProjectReportSettings":{"userId":"u-1","compare":{"showTags":true,"showGroups":false,"showTargetUrl":true,"showCommercial":true,"showRelevantUrl":true,"showFrequency":true},"history":{"showTags":true,"showGroups":true,"showTargetUrl":true,"showCommercial":true,"showRelevantUrl":true,"showFrequency":false},"export":{"showTags":true,"showGroups":true,"showTargetUrl":true,"showCommercial":true,"showRelevantUrl":true,"includeHistory":true,"selectedSyntaxes":[0,1,2]}},
			"phrasesCount":150,"frequencyCount":3,"orphanedTasksInLatestSession":2
		}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	out, err := c.Meta.Get(t.Context(), "p-1")
	if err != nil {
		t.Fatal(err)
	}
	if out.ID != "p-1" || out.Name != "Site" || out.URL != "https://site.tld" {
		t.Fatalf("meta=%+v", out)
	}
	if out.JobStatus != JobStatusQueued || out.Progress != 12 {
		t.Fatalf("status=%d progress=%d", out.JobStatus, out.Progress)
	}
	if out.QueuePosition == nil || *out.QueuePosition != 3 {
		t.Fatalf("queuePosition=%v", out.QueuePosition)
	}
	if out.QueuedSince == nil || out.StartedAt == nil {
		t.Fatalf("time fields nil: %v %v", out.QueuedSince, out.StartedAt)
	}
	if out.Source == nil || *out.Source != LaunchSourceSchedule {
		t.Fatalf("source=%v", out.Source)
	}
	if out.TotalRunSeconds != 42 {
		t.Fatalf("totalRunSeconds=%d", out.TotalRunSeconds)
	}
	if len(out.SearchParameters) != 1 || out.SearchParameters[0].ID != "sp-1" || out.SearchParameters[0].Top != 100 {
		t.Fatalf("params=%+v", out.SearchParameters)
	}
	if out.ActiveSearchParameterID == nil || *out.ActiveSearchParameterID != "sp-1" {
		t.Fatalf("activeParam=%v", out.ActiveSearchParameterID)
	}
	if out.UserProjectReportSettings == nil {
		t.Fatal("userSettings nil")
	}
	s := out.UserProjectReportSettings
	if s.UserID != "u-1" || s.Compare.ShowGroups != false || s.History.ShowFrequency != false {
		t.Fatalf("settings=%+v", s)
	}
	if !s.Export.IncludeHistory || len(s.Export.SelectedSyntaxes) != 3 {
		t.Fatalf("export=%+v", s.Export)
	}
	if out.PhrasesCount != 150 || out.FrequencyCount != 3 || out.OrphanedTasksInLatestSession != 2 {
		t.Fatalf("counts=%+v", out)
	}
}

func TestMeta_Get_AnonymousNulls(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"id":"p-1","name":"Site","url":"u","jobStatus":0,"progress":0,"queuePosition":null,"queuedSince":null,"source":null,"startedAt":null,"totalRunSeconds":0,"searchParameters":[],"activeSearchParameterId":null,"userProjectReportSettings":null,"phrasesCount":0,"frequencyCount":0,"orphanedTasksInLatestSession":0}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL), WithPublicMode())
	out, err := c.Meta.Get(t.Context(), "p-1")
	if err != nil {
		t.Fatal(err)
	}
	if out.ActiveSearchParameterID != nil || out.UserProjectReportSettings != nil {
		t.Fatalf("want nils, got %+v", out)
	}
	if out.QueuePosition != nil || out.QueuedSince != nil || out.Source != nil || out.StartedAt != nil {
		t.Fatalf("want nil runtime fields, got %+v", out)
	}
}

func TestMeta_Dictionary(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v2/projects/p-1/dictionary" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		io.WriteString(w, `{"dictionary":{"":["tagless"],"Brand":["a","b"],"Geo":["msk","spb"]}}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	out, err := c.Meta.Dictionary(t.Context(), "p-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Dictionary) != 3 {
		t.Fatalf("dict=%+v", out.Dictionary)
	}
	if len(out.Dictionary["Brand"]) != 2 || out.Dictionary["Brand"][1] != "b" {
		t.Fatalf("Brand=%+v", out.Dictionary["Brand"])
	}
	if len(out.Dictionary[""]) != 1 || out.Dictionary[""][0] != "tagless" {
		t.Fatalf("empty group=%+v", out.Dictionary[""])
	}
}

func TestMeta_JobStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v2/projects/p-1/job-status" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		io.WriteString(w, `{"jobStatus":1,"progress":55,"queuePosition":null,"queuedSince":null,"source":0,"startedAt":"2026-06-01T10:05:00Z","totalRunSeconds":120}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	out, err := c.Meta.JobStatus(t.Context(), "p-1")
	if err != nil {
		t.Fatal(err)
	}
	if out.JobStatus != JobStatusRunning || out.Progress != 55 || out.TotalRunSeconds != 120 {
		t.Fatalf("out=%+v", out)
	}
	if out.Source == nil || *out.Source != LaunchSourceUser {
		t.Fatalf("source=%v", out.Source)
	}
	if out.StartedAt == nil {
		t.Fatal("startedAt nil")
	}
}

func TestMeta_SaveSettings_Compare(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut || r.URL.Path != "/api/v2/projects/p-1/settings/compare" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body["$type"] != "compare" {
			t.Fatalf("discriminator=%v", body["$type"])
		}
		if body["showFrequency"] != true {
			t.Fatalf("showFrequency=%v", body["showFrequency"])
		}
		if body["showGroups"] != false {
			t.Fatalf("showGroups=%v", body["showGroups"])
		}
		if _, ok := body["selectedSyntaxes"]; ok {
			t.Fatalf("compare body must not carry selectedSyntaxes: %v", body)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	req := NewCompareSettings()
	req.ShowGroups = false
	if err := c.Meta.SaveSettings(t.Context(), "p-1", "compare", req); err != nil {
		t.Fatal(err)
	}
}

func TestMeta_SaveSettings_Export(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut || r.URL.Path != "/api/v2/projects/p-1/settings/export" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body["$type"] != "export" {
			t.Fatalf("discriminator=%v", body["$type"])
		}
		if body["includeHistory"] != true {
			t.Fatalf("includeHistory=%v", body["includeHistory"])
		}
		syn, ok := body["selectedSyntaxes"].([]any)
		if !ok || len(syn) != 2 {
			t.Fatalf("selectedSyntaxes=%v", body["selectedSyntaxes"])
		}
		if _, ok := body["showFrequency"]; ok {
			t.Fatalf("export body must not carry showFrequency: %v", body)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	req := NewExportSettings()
	req.IncludeHistory = true
	req.SelectedSyntaxes = []int{int(SyntaxNoQuotes), int(SyntaxQuotes)}
	if err := c.Meta.SaveSettings(t.Context(), "p-1", "export", req); err != nil {
		t.Fatal(err)
	}
}

func TestMeta_SaveActiveParameter(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut || r.URL.Path != "/api/v2/projects/p-1/active-parameter" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		var body UpdateActiveParamRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body.ParameterID != "sp-9" {
			t.Fatalf("parameterId=%q", body.ParameterID)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	if err := c.Meta.SaveActiveParameter(t.Context(), "p-1", UpdateActiveParamRequest{ParameterID: "sp-9"}); err != nil {
		t.Fatal(err)
	}
}

func TestMeta_ToggleScheduler(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v2/projects/p-1/scheduler/toggle" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		var body ToggleSchedulerRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if !body.Enabled {
			t.Fatalf("enabled=%v", body.Enabled)
		}
		io.WriteString(w, `{"enabled":true}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	enabled, err := c.Meta.ToggleScheduler(t.Context(), "p-1", ToggleSchedulerRequest{Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	if !enabled {
		t.Fatalf("enabled=%v", enabled)
	}
}

func TestMeta_ToggleScheduler_NoSchedule400(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		io.WriteString(w, `{"error":"У проекта нет настроенного расписания"}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	_, err := c.Meta.ToggleScheduler(t.Context(), "p-1", ToggleSchedulerRequest{Enabled: false})
	if err == nil {
		t.Fatal("want error")
	}
}
