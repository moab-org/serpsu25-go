package serpsu25

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestProjects_List(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v2/Projects" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("searchPattern") != "shop" {
			t.Fatalf("searchPattern=%q", q.Get("searchPattern"))
		}
		if q.Get("folderId") != "f-1" {
			t.Fatalf("folderId=%q", q.Get("folderId"))
		}
		if q.Get("sharingType") != "1" {
			t.Fatalf("sharingType=%q", q.Get("sharingType"))
		}
		if got := q["jobStatuses"]; len(got) != 2 || got[0] != "1" || got[1] != "4" {
			t.Fatalf("jobStatuses=%v", got)
		}
		if q.Get("pageSize") != "20" {
			t.Fatalf("pageSize=%q", q.Get("pageSize"))
		}
		if q.Get("pageNumber") != "2" {
			t.Fatalf("pageNumber=%q", q.Get("pageNumber"))
		}
		io.WriteString(w, `{"items":[{"id":"p-1","name":"Shop","url":"https://shop.example","jobStatus":1,"folder":"f-1","access":{"isOwner":true,"allowView":true,"allowEdit":true,"allowCheckPositions":true,"allowSharing":true},"projectInfo":{"phrasesCount":42,"lastUpdate":"2026-05-01T00:00:00Z","increased":3,"unchanged":30,"decreased":9},"searchContext":{"activeParameterId":"par-1","parameters":[{"id":"par-1","regionId":"reg-1","regionName":"Moscow","device":1,"searchSystem":1,"top":100,"isEnabled":true,"language":1,"searchDomainType":0}],"parameterInfos":{"par-1":{"visibility":12.5,"avgPosition":7.0,"inTop10":0.4,"inTop100":0.8,"visibilityPrev":10.0,"avgPositionPrev":8.0,"inTop10Prev":0.3,"inTop100Prev":0.7}}},"frequencyCount":3,"progress":0,"queuePosition":null,"queuedSince":null,"source":1,"startedAt":null,"totalRunSeconds":123,"runningParams":null,"scheduler":{"hasSchedule":true,"enabled":true,"label":"Daily 09:00"}}],"totalCount":1}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	folderID := "f-1"
	out, err := c.Projects.List(t.Context(), &ProjectListFilter{
		SearchPattern: ptr("shop"),
		FolderID:      &folderID,
		SharingType:   SharingTypeMyProjects,
		JobStatuses:   []int{1, 4},
		PageSize:      20,
		PageNumber:    2,
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.TotalCount != 1 || len(out.Items) != 1 {
		t.Fatalf("out=%+v", out)
	}
	p := out.Items[0]
	if p.ID != "p-1" || p.Name != "Shop" || p.URL != "https://shop.example" {
		t.Fatalf("p=%+v", p)
	}
	if p.JobStatus != JobStatusRunning {
		t.Fatalf("jobStatus=%d", p.JobStatus)
	}
	if p.Folder == nil || *p.Folder != "f-1" {
		t.Fatalf("folder=%v", p.Folder)
	}
	if !p.Access.IsOwner || !p.Access.AllowEdit {
		t.Fatalf("access=%+v", p.Access)
	}
	if p.ProjectInfo.PhrasesCount != 42 || p.ProjectInfo.Decreased != 9 {
		t.Fatalf("projectInfo=%+v", p.ProjectInfo)
	}
	if p.SearchContext.ActiveParameterID == nil || *p.SearchContext.ActiveParameterID != "par-1" {
		t.Fatalf("activeParameterId=%v", p.SearchContext.ActiveParameterID)
	}
	if len(p.SearchContext.Parameters) != 1 || p.SearchContext.Parameters[0].RegionName != "Moscow" {
		t.Fatalf("parameters=%+v", p.SearchContext.Parameters)
	}
	info, ok := p.SearchContext.ParameterInfos["par-1"]
	if !ok || info.Visibility == nil || *info.Visibility != 12.5 {
		t.Fatalf("parameterInfos=%+v", p.SearchContext.ParameterInfos)
	}
	if p.FrequencyCount != 3 || p.TotalRunSeconds != 123 {
		t.Fatalf("freq/run=%d/%d", p.FrequencyCount, p.TotalRunSeconds)
	}
	if p.Source == nil || *p.Source != LaunchSourceSchedule {
		t.Fatalf("source=%v", p.Source)
	}
	if p.Scheduler == nil || !p.Scheduler.HasSchedule || p.Scheduler.Label == nil || *p.Scheduler.Label != "Daily 09:00" {
		t.Fatalf("scheduler=%+v", p.Scheduler)
	}
}

func TestProjects_List_NilFilter(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.RawQuery != "" {
			t.Fatalf("expected no query, got %q", r.URL.RawQuery)
		}
		io.WriteString(w, `{"items":[],"totalCount":0}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	out, err := c.Projects.List(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if out.TotalCount != 0 || len(out.Items) != 0 {
		t.Fatalf("out=%+v", out)
	}
}

func TestProjects_List_OmitsEmptyFilter(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if _, ok := q["searchPattern"]; ok {
			t.Fatalf("searchPattern should be absent")
		}
		if _, ok := q["folderId"]; ok {
			t.Fatalf("folderId should be absent")
		}
		if _, ok := q["jobStatuses"]; ok {
			t.Fatalf("jobStatuses should be absent")
		}
		if q.Get("sharingType") != "0" {
			t.Fatalf("sharingType=%q, want 0", q.Get("sharingType"))
		}
		if q.Get("pageSize") != "10" {
			t.Fatalf("pageSize=%q, want 10", q.Get("pageSize"))
		}
		if q.Get("pageNumber") != "1" {
			t.Fatalf("pageNumber=%q, want 1", q.Get("pageNumber"))
		}
		io.WriteString(w, `{"items":[],"totalCount":0}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	if _, err := c.Projects.List(t.Context(), &ProjectListFilter{PageSize: 10, PageNumber: 1}); err != nil {
		t.Fatal(err)
	}
}

func TestProjects_Create(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v2/Projects" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		var body CreateProjectRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if body.Name != "Shop" || body.URL != "https://shop.example" {
			t.Fatalf("body=%+v", body)
		}
		if body.DraftProjectID != "draft-1" {
			t.Fatalf("draftProjectId=%q", body.DraftProjectID)
		}
		if body.Accuracy != AccuracyAccurate {
			t.Fatalf("accuracy=%d", body.Accuracy)
		}
		if len(body.Params) != 1 || body.Params[0].Region != "reg-1" {
			t.Fatalf("params=%+v", body.Params)
		}
		if !body.RunAfterCreation {
			t.Fatalf("runAfterCreation=%v", body.RunAfterCreation)
		}
		w.WriteHeader(201)
		io.WriteString(w, `{"id":"p-1","name":"Shop","url":"https://shop.example","folderId":null,"jobStatus":0,"progress":0,"isPublic":false,"dateCreated":"2026-06-01T00:00:00Z","accuracy":1,"params":[{"id":"par-1","regionId":"reg-1","device":1,"searchSystem":1,"top":2,"searchDomainType":0,"language":1,"isEnabled":true}],"activeParameterId":"par-1","competitors":[{"url":"https://comp.example","accuracy":0}],"scheduler":{"schedulerParams":0,"timeOfDay":{"hour":9,"minute":0}},"sendToEmail":{"general":true,"history":false},"frequencyTypes":[0,1],"searchSystemServices":false,"collectContextAdv":false,"phrases":[{"id":1,"phrase":"buy shoes","tag":"t","targetUrl":null,"group":null,"history":[{"date":"01.05.2026 00:00:00","position":5,"relevantUrl":"https://shop.example/p"}]}],"projectInfo":{"phrasesCount":1,"lastUpdate":null,"increased":0,"unchanged":0,"decreased":0}}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	out, err := c.Projects.Create(t.Context(), CreateProjectRequest{
		Name:             "Shop",
		URL:              "https://shop.example",
		Accuracy:         AccuracyAccurate,
		Competitors:      []CompetitorRequest{{URL: "https://comp.example", Accuracy: AccuracyOccurrence}},
		Scheduler:        Scheduler{SchedulerParams: SchedulerParamsDaily, TimeOfDay: &TimeOfDay{Hour: 9, Minute: 0}},
		Params:           []SearchParamRequest{{Region: "reg-1", Device: DeviceDesktop, Top: TopTop100, SearchSystem: SearchSystemGoogle, Language: LanguageRussian, SearchDomainType: SearchDomainRu, IsEnabled: true}},
		SendToEmail:      SendToEmail{General: true},
		FrequencyTypes:   []Syntax{SyntaxNoQuotes, SyntaxQuotes},
		RunAfterCreation: true,
		DraftProjectID:   "draft-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.ID != "p-1" || out.Name != "Shop" {
		t.Fatalf("out=%+v", out)
	}
	if out.JobStatus != JobStatusPaused || out.IsPublic {
		t.Fatalf("status/public=%d/%v", out.JobStatus, out.IsPublic)
	}
	if out.FolderID != nil {
		t.Fatalf("folderId=%v", out.FolderID)
	}
	if len(out.Params) != 1 || out.Params[0].RegionID != "reg-1" || out.Params[0].Top != 2 {
		t.Fatalf("params=%+v", out.Params)
	}
	if len(out.Competitors) != 1 || out.Competitors[0].URL != "https://comp.example" {
		t.Fatalf("competitors=%+v", out.Competitors)
	}
	if len(out.FrequencyTypes) != 2 || out.FrequencyTypes[1] != SyntaxQuotes {
		t.Fatalf("frequencyTypes=%+v", out.FrequencyTypes)
	}
	if len(out.Phrases) != 1 || out.Phrases[0].ID != 1 || out.Phrases[0].Phrase != "buy shoes" {
		t.Fatalf("phrases=%+v", out.Phrases)
	}
	if len(out.Phrases[0].History) != 1 || out.Phrases[0].History[0].Position == nil || *out.Phrases[0].History[0].Position != 5 {
		t.Fatalf("history=%+v", out.Phrases[0].History)
	}
	if out.ProjectInfo == nil || out.ProjectInfo.PhrasesCount != 1 {
		t.Fatalf("projectInfo=%+v", out.ProjectInfo)
	}
}

func TestProjects_Create_OmitsOptionalAndSendsEnumsAsInts(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var m map[string]any
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if _, ok := m["folderId"]; ok {
			t.Fatalf("folderId should be omitted when nil")
		}
		if _, ok := m["activeParameterId"]; ok {
			t.Fatalf("activeParameterId should be omitted when nil")
		}
		if got, ok := m["accuracy"].(float64); !ok || got != 2 {
			t.Fatalf("accuracy on wire = %v (want 2)", m["accuracy"])
		}
		params := m["params"].([]any)
		p0 := params[0].(map[string]any)
		if got := p0["device"].(float64); got != 1 {
			t.Fatalf("device on wire = %v (want 1)", got)
		}
		w.WriteHeader(201)
		io.WriteString(w, `{"id":"p-9"}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	_, err := c.Projects.Create(t.Context(), CreateProjectRequest{
		Name:           "X",
		URL:            "https://x.example",
		Accuracy:       AccuracySubdomains,
		Params:         []SearchParamRequest{{Region: "reg-1", Device: DeviceDesktop}},
		DraftProjectID: "draft-1",
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestProjects_Get(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v2/Projects/p-1" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		io.WriteString(w, `{"id":"p-1","name":"Shop","url":"https://shop.example","folderId":"f-1","jobStatus":0,"progress":0,"isPublic":true,"dateCreated":"2026-06-01T00:00:00Z","accuracy":0,"params":[],"activeParameterId":null,"competitors":[],"scheduler":{"schedulerParams":2},"sendToEmail":{"general":false,"history":false},"frequencyTypes":[],"searchSystemServices":false,"collectContextAdv":false,"phrases":[],"projectInfo":null}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	out, err := c.Projects.Get(t.Context(), "p-1")
	if err != nil {
		t.Fatal(err)
	}
	if out.ID != "p-1" || !out.IsPublic {
		t.Fatalf("out=%+v", out)
	}
	if out.FolderID == nil || *out.FolderID != "f-1" {
		t.Fatalf("folderId=%v", out.FolderID)
	}
	if out.ActiveParameterID != nil {
		t.Fatalf("activeParameterId=%v", out.ActiveParameterID)
	}
	if out.Scheduler.SchedulerParams != SchedulerParamsManually {
		t.Fatalf("scheduler=%+v", out.Scheduler)
	}
	if out.ProjectInfo != nil {
		t.Fatalf("projectInfo=%+v", out.ProjectInfo)
	}
}

func TestProjects_Get_PublicMode(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Public-Mode") != "true" {
			t.Fatalf("X-Public-Mode=%q", r.Header.Get("X-Public-Mode"))
		}
		io.WriteString(w, `{"id":"p-1","isPublic":true}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL), WithPublicMode())
	if _, err := c.Projects.Get(t.Context(), "p-1"); err != nil {
		t.Fatal(err)
	}
}

func TestProjects_Update(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut || r.URL.Path != "/api/v2/Projects/p-1" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		var body UpdateProjectRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if body.Name != "Shop v2" || body.URL != "https://shop.example" {
			t.Fatalf("body=%+v", body)
		}
		raw, _ := json.Marshal(body)
		var m map[string]any
		json.Unmarshal(raw, &m)
		if _, ok := m["runAfterCreation"]; ok {
			t.Fatalf("UpdateProjectRequest must not carry runAfterCreation")
		}
		if _, ok := m["draftProjectId"]; ok {
			t.Fatalf("UpdateProjectRequest must not carry draftProjectId")
		}
		io.WriteString(w, `{"id":"p-1","name":"Shop v2","jobStatus":0,"progress":0}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	out, err := c.Projects.Update(t.Context(), "p-1", UpdateProjectRequest{
		Name:     "Shop v2",
		URL:      "https://shop.example",
		Accuracy: AccuracyOccurrence,
		Params:   []SearchParamRequest{{Region: "reg-1"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.ID != "p-1" || out.Name != "Shop v2" {
		t.Fatalf("out=%+v", out)
	}
}

func TestProjects_Delete(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete || r.URL.Path != "/api/v2/Projects" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		var body DeleteProjectsRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if len(body.ProjectIds) != 2 || body.ProjectIds[0] != "p-1" || body.ProjectIds[1] != "p-2" {
			t.Fatalf("projectIds=%v", body.ProjectIds)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	if err := c.Projects.Delete(t.Context(), DeleteProjectsRequest{ProjectIds: []string{"p-1", "p-2"}}); err != nil {
		t.Fatal(err)
	}
}

func TestProjects_ValidateStep(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v2/Projects/validate-step" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		var body ValidateStepRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if body.Step != StepNameURL || !body.IsNew {
			t.Fatalf("body=%+v", body)
		}
		if body.Project.Name != "Shop" {
			t.Fatalf("project=%+v", body.Project)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	err := c.Projects.ValidateStep(t.Context(), ValidateStepRequest{
		Step:    StepNameURL,
		Project: CreateProjectRequest{Name: "Shop", URL: "https://shop.example", DraftProjectID: "draft-1"},
		IsNew:   true,
	})
	if err != nil {
		t.Fatal(err)
	}
}

func ptr[T any](v T) *T { return &v }
