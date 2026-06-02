package serpsu25

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// ProjectReportMetaResponse is the report "header" of a single project, returned
// by Meta.Get. It bundles project metadata, all check parameters (with regions
// already resolved into RegionName), the current job status and — depending on
// that status — runtime information. ActiveSearchParameterID and
// UserProjectReportSettings are per-user and are nil in anonymous/public mode.
type ProjectReportMetaResponse struct {
	ID                           string                     `json:"id"`
	Name                         string                     `json:"name"`
	URL                          string                     `json:"url"`
	JobStatus                    JobStatus                  `json:"jobStatus"`
	Progress                     int                        `json:"progress"`
	QueuePosition                *int                       `json:"queuePosition"`
	QueuedSince                  *time.Time                 `json:"queuedSince"`
	Source                       *LaunchSource              `json:"source"`
	StartedAt                    *time.Time                 `json:"startedAt"`
	TotalRunSeconds              int64                      `json:"totalRunSeconds"`
	SearchParameters             []ReportParameterView      `json:"searchParameters"`
	ActiveSearchParameterID      *string                    `json:"activeSearchParameterId"`
	UserProjectReportSettings    *UserProjectReportSettings `json:"userProjectReportSettings"`
	PhrasesCount                 int                        `json:"phrasesCount"`
	FrequencyCount               int                        `json:"frequencyCount"`
	OrphanedTasksInLatestSession int64                      `json:"orphanedTasksInLatestSession"`
}

// UserProjectReportSettings holds a single user's display settings for a
// project's report, split into the Compare, History and Export blocks.
type UserProjectReportSettings struct {
	UserID  string              `json:"userId"`
	Compare WebReportViewConfig `json:"compare"`
	History WebReportViewConfig `json:"history"`
	Export  ExportReportConfig  `json:"export"`
}

// WebReportViewConfig is the column visibility configuration for the Compare and
// History report tabs.
type WebReportViewConfig struct {
	ShowTags        bool `json:"showTags"`
	ShowGroups      bool `json:"showGroups"`
	ShowTargetURL   bool `json:"showTargetUrl"`
	ShowCommercial  bool `json:"showCommercial"`
	ShowRelevantURL bool `json:"showRelevantUrl"`
	ShowFrequency   bool `json:"showFrequency"`
}

// ExportReportConfig is the export configuration. Unlike WebReportViewConfig it
// has no ShowFrequency field; instead it carries IncludeHistory and the selected
// Wordstat syntaxes (raw ints of the Syntax enum).
type ExportReportConfig struct {
	ShowTags         bool  `json:"showTags"`
	ShowGroups       bool  `json:"showGroups"`
	ShowTargetURL    bool  `json:"showTargetUrl"`
	ShowCommercial   bool  `json:"showCommercial"`
	ShowRelevantURL  bool  `json:"showRelevantUrl"`
	IncludeHistory   bool  `json:"includeHistory"`
	SelectedSyntaxes []int `json:"selectedSyntaxes"`
}

// JobStatusResponse is the lightweight polling counterpart of Meta.Get: just the
// job status, progress and the status-dependent runtime fields, without
// parameters, dictionaries or per-user settings.
type JobStatusResponse struct {
	JobStatus       JobStatus     `json:"jobStatus"`
	Progress        int           `json:"progress"`
	QueuePosition   *int          `json:"queuePosition"`
	QueuedSince     *time.Time    `json:"queuedSince"`
	Source          *LaunchSource `json:"source"`
	StartedAt       *time.Time    `json:"startedAt"`
	TotalRunSeconds int64         `json:"totalRunSeconds"`
}

// ProjectReportDictionaryResponse wraps the project's group→tags dictionary used
// to build report filters: each key is a group name (the empty group is "") and
// each value is that group's sorted, unique tags.
type ProjectReportDictionaryResponse struct {
	Dictionary map[string][]string `json:"dictionary"`
}

// SettingsRequest is the polymorphic body of Meta.SaveSettings. Its Type field is
// the "$type" discriminator and must match the {type} path segment
// (compare|history|export). Build one with NewCompareSettings, NewHistorySettings
// or NewExportSettings; marshalling emits only the fields valid for Type
// (ShowFrequency for compare/history, SelectedSyntaxes+IncludeHistory for export).
type SettingsRequest struct {
	Type string // "$type" discriminator: compare | history | export

	ShowTags        bool
	ShowGroups      bool
	ShowTargetURL   bool
	ShowCommercial  bool
	ShowRelevantURL bool

	// compare/history only
	ShowFrequency bool

	// export only
	SelectedSyntaxes []int
	IncludeHistory   bool
}

func newWebSettings(discriminator string) SettingsRequest {
	return SettingsRequest{
		Type:            discriminator,
		ShowTags:        true,
		ShowGroups:      true,
		ShowTargetURL:   true,
		ShowCommercial:  true,
		ShowRelevantURL: true,
		ShowFrequency:   true,
	}
}

// NewCompareSettings returns a SettingsRequest for the Compare tab with the
// server defaults (every flag true).
func NewCompareSettings() SettingsRequest { return newWebSettings("compare") }

// NewHistorySettings returns a SettingsRequest for the History tab with the
// server defaults (every flag true).
func NewHistorySettings() SettingsRequest { return newWebSettings("history") }

// NewExportSettings returns a SettingsRequest for export with the server defaults
// (visibility flags true, IncludeHistory false, all six Wordstat syntaxes).
func NewExportSettings() SettingsRequest {
	return SettingsRequest{
		Type:             "export",
		ShowTags:         true,
		ShowGroups:       true,
		ShowTargetURL:    true,
		ShowCommercial:   true,
		ShowRelevantURL:  true,
		IncludeHistory:   false,
		SelectedSyntaxes: []int{0, 1, 2, 3, 4, 5},
	}
}

func (r SettingsRequest) MarshalJSON() ([]byte, error) {
	m := map[string]any{
		"$type":           r.Type,
		"showTags":        r.ShowTags,
		"showGroups":      r.ShowGroups,
		"showTargetUrl":   r.ShowTargetURL,
		"showCommercial":  r.ShowCommercial,
		"showRelevantUrl": r.ShowRelevantURL,
	}
	if r.Type == "export" {
		syntaxes := r.SelectedSyntaxes
		if syntaxes == nil {
			syntaxes = []int{}
		}
		m["selectedSyntaxes"] = syntaxes
		m["includeHistory"] = r.IncludeHistory
	} else {
		m["showFrequency"] = r.ShowFrequency
	}
	return json.Marshal(m)
}

// UpdateActiveParamRequest is the body of Meta.SaveActiveParameter. ParameterID
// is the ReportParameterView.Id to mark as the current user's active parameter;
// it is not validated against the project's existing parameters.
type UpdateActiveParamRequest struct {
	ParameterID string `json:"parameterId"`
}

// ToggleSchedulerRequest is the body of Meta.ToggleScheduler. Enabled=true
// resumes the project's Quartz schedule, false pauses it.
type ToggleSchedulerRequest struct {
	Enabled bool `json:"enabled"`
}

type toggleSchedulerResponse struct {
	Enabled bool `json:"enabled"`
}

// Get loads the report header for the project: metadata, all check parameters,
// job status and status-dependent runtime info. Works anonymously for public
// projects when the client was created with WithPublicMode.
func (s *MetaService) Get(ctx context.Context, projectID string) (*ProjectReportMetaResponse, error) {
	var out ProjectReportMetaResponse
	if err := s.client.do(ctx, http.MethodGet, fmt.Sprintf("/projects/%s/meta", projectID), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Dictionary returns the project's group→tags dictionary for building report
// filters. Works anonymously for public projects with WithPublicMode.
func (s *MetaService) Dictionary(ctx context.Context, projectID string) (*ProjectReportDictionaryResponse, error) {
	var out ProjectReportDictionaryResponse
	if err := s.client.do(ctx, http.MethodGet, fmt.Sprintf("/projects/%s/dictionary", projectID), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// JobStatus returns the lightweight job-status snapshot for the project, intended
// for frequent polling. Works anonymously for public projects with WithPublicMode.
func (s *MetaService) JobStatus(ctx context.Context, projectID string) (*JobStatusResponse, error) {
	var out JobStatusResponse
	if err := s.client.do(ctx, http.MethodGet, fmt.Sprintf("/projects/%s/job-status", projectID), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SaveSettings persists the current user's report display settings for the given
// block. settingsType must be one of compare, history or export (case-insensitive)
// and must match req.Type. Requires an authenticated user with View permission.
func (s *MetaService) SaveSettings(ctx context.Context, projectID, settingsType string, req SettingsRequest) error {
	return s.client.do(ctx, http.MethodPut, fmt.Sprintf("/projects/%s/settings/%s", projectID, settingsType), nil, req, nil)
}

// SaveActiveParameter persists the current user's active check parameter for the
// project. Requires an authenticated user with View permission.
func (s *MetaService) SaveActiveParameter(ctx context.Context, projectID string, req UpdateActiveParamRequest) error {
	return s.client.do(ctx, http.MethodPut, fmt.Sprintf("/projects/%s/active-parameter", projectID), nil, req, nil)
}

// ToggleScheduler resumes (Enabled=true) or pauses (Enabled=false) the project's
// Quartz schedule and returns the resulting enabled state. Requires an
// authenticated user with Edit permission; returns an error if the project has no
// configured schedule.
func (s *MetaService) ToggleScheduler(ctx context.Context, projectID string, req ToggleSchedulerRequest) (bool, error) {
	var out toggleSchedulerResponse
	if err := s.client.do(ctx, http.MethodPost, fmt.Sprintf("/projects/%s/scheduler/toggle", projectID), nil, req, &out); err != nil {
		return false, err
	}
	return out.Enabled, nil
}
