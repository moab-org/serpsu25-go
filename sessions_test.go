package serpsu25

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSessions_EndpointsStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v2/projects/session/endpoints/status" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		io.WriteString(w, `{"endpoints":{"Yandex":{"isEnabled":true,"statusDate":"2026-06-01T10:00:00Z"},"Google":{"isEnabled":false,"statusDate":null}}}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	out, err := c.Sessions.EndpointsStatus(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Endpoints) != 2 {
		t.Fatalf("endpoints len=%d", len(out.Endpoints))
	}
	y, ok := out.Endpoints[EndpointTypeYandex]
	if !ok || !y.IsEnabled || y.StatusDate == nil {
		t.Fatalf("yandex=%+v ok=%v", y, ok)
	}
	g, ok := out.Endpoints[EndpointTypeGoogle]
	if !ok || g.IsEnabled || g.StatusDate != nil {
		t.Fatalf("google=%+v ok=%v", g, ok)
	}
}

func TestSessions_Start(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v2/projects/session/start" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		raw, _ := io.ReadAll(r.Body)
		var m map[string]any
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if _, present := m["projectIds"]; present {
			t.Fatalf("computed projectIds must not be sent, body=%s", raw)
		}
		targets, ok := m["targets"].([]any)
		if !ok || len(targets) != 1 {
			t.Fatalf("targets=%v", m["targets"])
		}
		t0 := targets[0].(map[string]any)
		if t0["projectId"] != "p-1" {
			t.Fatalf("projectId=%v", t0["projectId"])
		}
		pids := t0["parameterIds"].([]any)
		if len(pids) != 2 || pids[0] != "par-1" || pids[1] != "par-2" {
			t.Fatalf("parameterIds=%v", t0["parameterIds"])
		}
		io.WriteString(w, `{"startedIds":["p-1"],"skippedProjects":[{"projectId":"p-2","reason":2}]}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	out, err := c.Sessions.Start(t.Context(), StartProjectsRequest{
		Targets: []StartProjectsItemRequest{
			{ProjectID: "p-1", ParameterIDs: []string{"par-1", "par-2"}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(out.StartedIds) != 1 || out.StartedIds[0] != "p-1" {
		t.Fatalf("startedIds=%v", out.StartedIds)
	}
	if len(out.SkippedProjects) != 1 {
		t.Fatalf("skipped len=%d", len(out.SkippedProjects))
	}
	if out.SkippedProjects[0].ProjectID != "p-2" || out.SkippedProjects[0].Reason != SkipReasonAlreadyRunning {
		t.Fatalf("skipped=%+v", out.SkippedProjects[0])
	}
}

func TestSessions_Pause(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v2/projects/session/pause" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		var body PauseProjectRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if len(body.ProjectIDs) != 2 || body.ProjectIDs[0] != "p-1" || body.ProjectIDs[1] != "p-2" {
			t.Fatalf("projectIds=%v", body.ProjectIDs)
		}
		io.WriteString(w, `{"pausedIds":["p-1"],"skippedIds":["p-2"]}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	out, err := c.Sessions.Pause(t.Context(), PauseProjectRequest{ProjectIDs: []string{"p-1", "p-2"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(out.PausedIds) != 1 || out.PausedIds[0] != "p-1" {
		t.Fatalf("pausedIds=%v", out.PausedIds)
	}
	if len(out.SkippedIds) != 1 || out.SkippedIds[0] != "p-2" {
		t.Fatalf("skippedIds=%v", out.SkippedIds)
	}
}

func TestSessions_Cancel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v2/projects/session/cancel" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		var body PauseProjectRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if len(body.ProjectIDs) != 1 || body.ProjectIDs[0] != "p-9" {
			t.Fatalf("projectIds=%v", body.ProjectIDs)
		}
		io.WriteString(w, `{"pausedIds":["p-9"],"skippedIds":[]}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	out, err := c.Sessions.Cancel(t.Context(), PauseProjectRequest{ProjectIDs: []string{"p-9"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(out.PausedIds) != 1 || out.PausedIds[0] != "p-9" {
		t.Fatalf("pausedIds (cancelled ids)=%v", out.PausedIds)
	}
	if len(out.SkippedIds) != 0 {
		t.Fatalf("skippedIds=%v", out.SkippedIds)
	}
}

func TestSessions_Resume(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v2/projects/session/resume" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		raw, _ := io.ReadAll(r.Body)
		var m map[string]any
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		ids := m["projectIds"].([]any)
		if len(ids) != 1 || ids[0] != "p-1" {
			t.Fatalf("projectIds=%v", m["projectIds"])
		}
		if m["mode"] != "Fresh" {
			t.Fatalf("mode on wire = %v (want \"Fresh\" string)", m["mode"])
		}
		io.WriteString(w, `{"resumedSessionIds":["s-1"],"startedFreshProjectIds":["p-1"],"requiresUserChoice":[{"projectId":"p-2","sessionId":"s-2","ageHours":30.5}],"skippedProjects":[]}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	out, err := c.Sessions.Resume(t.Context(), ResumeProjectsRequest{
		ProjectIDs: []string{"p-1"},
		Mode:       ResumeFresh,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(out.ResumedSessionIds) != 1 || out.ResumedSessionIds[0] != "s-1" {
		t.Fatalf("resumedSessionIds=%v", out.ResumedSessionIds)
	}
	if len(out.StartedFreshProjectIds) != 1 || out.StartedFreshProjectIds[0] != "p-1" {
		t.Fatalf("startedFreshProjectIds=%v", out.StartedFreshProjectIds)
	}
	if len(out.RequiresUserChoice) != 1 {
		t.Fatalf("requiresUserChoice len=%d", len(out.RequiresUserChoice))
	}
	rc := out.RequiresUserChoice[0]
	if rc.ProjectID != "p-2" || rc.SessionID != "s-2" || rc.AgeHours != 30.5 {
		t.Fatalf("requiresUserChoice[0]=%+v", rc)
	}
}

func TestSessions_Resume_DefaultModeAutoSerialized(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var m map[string]any
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if m["mode"] != "Auto" {
			t.Fatalf("mode on wire = %v (want \"Auto\")", m["mode"])
		}
		io.WriteString(w, `{"resumedSessionIds":[],"startedFreshProjectIds":[],"requiresUserChoice":[],"skippedProjects":[]}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	_, err := c.Sessions.Resume(t.Context(), ResumeProjectsRequest{ProjectIDs: []string{"p-1"}})
	if err != nil {
		t.Fatal(err)
	}
}
