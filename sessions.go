package serpsu25

import (
	"context"
	"net/http"
	"time"
)

// StartProjectsItemRequest pairs a project with the search-parameter ids to
// capture in a Sessions.Start call. The server filters ParameterIDs down to the
// project's currently enabled parameters; an empty list captures nothing eligible.
type StartProjectsItemRequest struct {
	ProjectID    string   `json:"projectId"`
	ParameterIDs []string `json:"parameterIds"`
}

// StartProjectsRequest is the body of Sessions.Start: the per-project targets to
// capture positions for now. The C# request also exposes a computed projectIds
// property derived from Targets, but it has no setter and must not be sent — only
// targets is serialized here. An empty Targets list yields a 400 from the server.
type StartProjectsRequest struct {
	Targets []StartProjectsItemRequest `json:"targets"`
}

// PauseProjectRequest is the body of both Sessions.Pause and Sessions.Cancel: the
// project ids to act on. An empty list yields a 400 from the server.
type PauseProjectRequest struct {
	ProjectIDs []string `json:"projectIds"`
}

// ResumeProjectsRequest is the body of Sessions.Resume: the project ids to resume
// and the resume strategy. Mode defaults to ResumeAuto and is serialized as a JSON
// string ("Auto"/"Continue"/"Fresh").
type ResumeProjectsRequest struct {
	ProjectIDs []string   `json:"projectIds"`
	Mode       ResumeMode `json:"mode"`
}

// SkippedProjectInfo describes a project that a session operation did not apply to,
// with the reason it was skipped (Reason is serialized as an int on the wire).
type SkippedProjectInfo struct {
	ProjectID string     `json:"projectId"`
	Reason    SkipReason `json:"reason"`
}

// ProjectStartResult is returned by Sessions.Start. Partial success is normal:
// StartedIds are the projects moved to Running and dispatched, while
// SkippedProjects lists the rest with a per-project reason.
type ProjectStartResult struct {
	StartedIds      []string             `json:"startedIds"`
	SkippedProjects []SkippedProjectInfo `json:"skippedProjects"`
}

// ProjectPauseResult is returned by both Sessions.Pause and Sessions.Cancel.
// For Pause, PausedIds are the projects paused. For Cancel, PausedIds actually
// holds the CANCELLED project ids (the type is reused; the field name is a quirk).
// SkippedIds are the requested ids that had no active/cancellable session.
type ProjectPauseResult struct {
	PausedIds  []string `json:"pausedIds"`
	SkippedIds []string `json:"skippedIds"`
}

// ProjectResumeChoiceRequired identifies a project whose latest finishable session
// is too old (Auto mode, age >= 24h) for the server to resume automatically: the
// caller must re-issue Resume with an explicit ResumeContinue or ResumeFresh mode.
type ProjectResumeChoiceRequired struct {
	ProjectID string  `json:"projectId"`
	SessionID string  `json:"sessionId"`
	AgeHours  float64 `json:"ageHours"`
}

// ResumeProjectResult is returned by Sessions.Resume. ResumedSessionIds are SESSION
// ids that were reactivated/continued; StartedFreshProjectIds are PROJECT ids
// started as a new session (do not conflate the two). RequiresUserChoice lists
// projects awaiting an explicit Continue/Fresh decision — when it is non-empty and
// nothing was resumed or started, the endpoint responds 409 (still with this body).
type ResumeProjectResult struct {
	ResumedSessionIds      []string                      `json:"resumedSessionIds"`
	StartedFreshProjectIds []string                      `json:"startedFreshProjectIds"`
	RequiresUserChoice     []ProjectResumeChoiceRequired `json:"requiresUserChoice"`
	SkippedProjects        []SkippedProjectInfo          `json:"skippedProjects"`
}

// EndpointStatus is the enabled-state of a single parser endpoint. StatusDate is
// the time the status was last changed, or nil if it was never set.
type EndpointStatus struct {
	IsEnabled  bool       `json:"isEnabled"`
	StatusDate *time.Time `json:"statusDate"`
}

// ParserEndpointsOptions reports the current enabled-state of each parser endpoint,
// read from live application config. The map is keyed by parser type, which is
// serialized as the enum name ("Yandex"/"Google"/"WordStat"/"None").
type ParserEndpointsOptions struct {
	Endpoints map[EndpointType]EndpointStatus `json:"endpoints"`
}

// EndpointsStatus returns the current enabled-state of the Yandex, Google and
// Wordstat parser endpoints from live application config. It requires only an
// authorized user (no project rights) and is not available anonymously.
func (s *SessionsService) EndpointsStatus(ctx context.Context) (*ParserEndpointsOptions, error) {
	var out ParserEndpointsOptions
	if err := s.client.do(ctx, http.MethodGet, "/projects/session/endpoints/status", nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Start launches a "capture positions now" check for the given per-project targets.
// It is a bulk, partial-success operation: eligible projects are reserved and
// dispatched (StartedIds) while ineligible ones are reported in SkippedProjects.
// The caller must hold CheckPositions rights on every target project.
func (s *SessionsService) Start(ctx context.Context, req StartProjectsRequest) (*ProjectStartResult, error) {
	var out ProjectStartResult
	if err := s.client.do(ctx, http.MethodPost, "/projects/session/start", nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Pause pauses active checks for the given projects, keeping their sessions in a
// resumable Paused state and preventing the scheduler from auto-resuming them.
// PausedIds are the projects paused; SkippedIds had no active session. The caller
// must hold CheckPositions rights on every project.
func (s *SessionsService) Pause(ctx context.Context, req PauseProjectRequest) (*ProjectPauseResult, error) {
	var out ProjectPauseResult
	if err := s.client.do(ctx, http.MethodPost, "/projects/session/pause", nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Cancel hard-cancels checks for the given projects, terminating their sessions and
// returning the projects to a neutral, re-runnable state. In the result, PausedIds
// holds the CANCELLED project ids (the field name is a quirk of the reused type) and
// SkippedIds had no cancellable session. The caller must hold CheckPositions rights
// on every project.
func (s *SessionsService) Cancel(ctx context.Context, req PauseProjectRequest) (*ProjectPauseResult, error) {
	var out ProjectPauseResult
	if err := s.client.do(ctx, http.MethodPost, "/projects/session/cancel", nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Resume resumes paused/failed/cancelled checks for the given projects according to
// Mode (Auto, Continue or Fresh). With ResumeAuto, sessions older than 24h are
// returned in RequiresUserChoice instead of being resumed; when that list is
// non-empty and nothing else was resumed or started, the server responds 409 — which
// this client surfaces as an *APIError (StatusCode 409). The caller must hold
// CheckPositions rights on every project.
func (s *SessionsService) Resume(ctx context.Context, req ResumeProjectsRequest) (*ResumeProjectResult, error) {
	var out ResumeProjectResult
	if err := s.client.do(ctx, http.MethodPost, "/projects/session/resume", nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
