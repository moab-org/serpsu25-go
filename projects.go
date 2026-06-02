package serpsu25

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// ProjectListFilter selects and paginates the projects returned by
// ProjectsService.List. All fields are optional; a nil filter lists the first
// page with server defaults (page size 10, page 1, all projects).
type ProjectListFilter struct {
	SearchPattern *string
	FolderID      *string
	SharingType   SharingType
	JobStatuses   []int
	PageSize      int
	PageNumber    int
}

func (f *ProjectListFilter) query() url.Values {
	q := url.Values{}
	if f == nil {
		return q
	}
	if f.SearchPattern != nil {
		q.Set("searchPattern", *f.SearchPattern)
	}
	if f.FolderID != nil {
		q.Set("folderId", *f.FolderID)
	}
	q.Set("sharingType", strconv.Itoa(int(f.SharingType)))
	for _, s := range f.JobStatuses {
		q.Add("jobStatuses", strconv.Itoa(s))
	}
	q.Set("pageSize", strconv.Itoa(f.PageSize))
	q.Set("pageNumber", strconv.Itoa(f.PageNumber))
	return q
}

// ProjectAccessShortResponse describes the current user's rights on a project.
type ProjectAccessShortResponse struct {
	IsOwner             bool `json:"isOwner"`
	AllowView           bool `json:"allowView"`
	AllowEdit           bool `json:"allowEdit"`
	AllowCheckPositions bool `json:"allowCheckPositions"`
	AllowSharing        bool `json:"allowSharing"`
}

// ProjectInfoShortResponse holds per-project aggregates: phrase count, last
// position-check date, and the rise/unchanged/drop dynamics.
type ProjectInfoShortResponse struct {
	PhrasesCount int        `json:"phrasesCount"`
	LastUpdate   *time.Time `json:"lastUpdate"`
	Increased    int        `json:"increased"`
	Unchanged    int        `json:"unchanged"`
	Decreased    int        `json:"decreased"`
}

// ReportParameterInfoResponse holds current and previous-period statistics for a
// single check parameter.
type ReportParameterInfoResponse struct {
	Visibility      *float64 `json:"visibility"`
	AvgPosition     *float64 `json:"avgPosition"`
	InTop10         *float64 `json:"inTop10"`
	InTop100        *float64 `json:"inTop100"`
	VisibilityPrev  *float64 `json:"visibilityPrev"`
	AvgPositionPrev *float64 `json:"avgPositionPrev"`
	InTop10Prev     *float64 `json:"inTop10Prev"`
	InTop100Prev    *float64 `json:"inTop100Prev"`
}

// SearchContextShortResponse is the project's check-parameter context: the
// caller's active parameter, all parameters (including disabled), and per-parameter
// statistics keyed by parameter id.
type SearchContextShortResponse struct {
	ActiveParameterID *string                                `json:"activeParameterId"`
	Parameters        []ReportParameterView                  `json:"parameters"`
	ParameterInfos    map[string]ReportParameterInfoResponse `json:"parameterInfos"`
}

// ProjectParamProgress reports the per-parameter progress of a project's currently
// running check session.
type ProjectParamProgress struct {
	SearchSystem SearchSystem `json:"searchSystem"`
	Device       Device       `json:"device"`
	Top          Top          `json:"top"`
	Region       string       `json:"region"`
	Planned      int64        `json:"planned"`
	Completed    int64        `json:"completed"`
	Finished     bool         `json:"finished"`
	Percent      int          `json:"percent"`
}

// ProjectSchedulerInfoShort summarizes a project's scheduling status.
type ProjectSchedulerInfoShort struct {
	HasSchedule bool    `json:"hasSchedule"`
	Enabled     bool    `json:"enabled"`
	Label       *string `json:"label"`
}

// ProjectShortResponse is a project as listed by ProjectsService.List. Note the
// folder id is exposed under "folder" here (vs "folderId" in the detail response),
// and JobStatus is the effective, session-corrected status.
type ProjectShortResponse struct {
	ID              string                     `json:"id"`
	Name            string                     `json:"name"`
	URL             string                     `json:"url"`
	JobStatus       JobStatus                  `json:"jobStatus"`
	Folder          *string                    `json:"folder"`
	Access          ProjectAccessShortResponse `json:"access"`
	ProjectInfo     ProjectInfoShortResponse   `json:"projectInfo"`
	SearchContext   SearchContextShortResponse `json:"searchContext"`
	FrequencyCount  int                        `json:"frequencyCount"`
	Progress        int                        `json:"progress"`
	QueuePosition   *int                       `json:"queuePosition"`
	QueuedSince     *time.Time                 `json:"queuedSince"`
	Source          *LaunchSource              `json:"source"`
	StartedAt       *time.Time                 `json:"startedAt"`
	TotalRunSeconds int64                      `json:"totalRunSeconds"`
	RunningParams   []ProjectParamProgress     `json:"runningParams"`
	Scheduler       *ProjectSchedulerInfoShort `json:"scheduler"`
}

// TimeOfDay is a wall-clock time used by the project scheduler.
type TimeOfDay struct {
	Hour   int `json:"hour"`
	Minute int `json:"minute"`
}

// DayTime selects a weekday and time for a ByDays schedule.
type DayTime struct {
	Day     DayOfWeek `json:"day"`
	Checked bool      `json:"checked"`
	Hour    int       `json:"hour"`
	Minute  int       `json:"minute"`
}

// SpecificDateTime is a one-off scheduled run for a SpecificDate schedule.
type SpecificDateTime struct {
	DateTime time.Time `json:"dateTime"`
	IsActive bool      `json:"isActive"`
}

// NthDayOfWeekSettings configures an NthDayOfWeekInMonth schedule (e.g. the 1st and
// 3rd Monday of each month; -1 means the last occurrence).
type NthDayOfWeekSettings struct {
	DayOfWeek   DayOfWeek `json:"dayOfWeek"`
	Occurrences []int     `json:"occurrences"`
	Time        TimeOfDay `json:"time"`
}

// Scheduler defines a project's check schedule. Only the fields relevant to the
// selected SchedulerParams mode are populated.
type Scheduler struct {
	SchedulerParams      SchedulerParams       `json:"schedulerParams"`
	DayTimes             []DayTime             `json:"dayTimes,omitempty"`
	SpecificDateTimes    []SpecificDateTime    `json:"specificDateTimes,omitempty"`
	NthDayOfWeekSettings *NthDayOfWeekSettings `json:"nthDayOfWeekSettings,omitempty"`
	TimeOfDay            *TimeOfDay            `json:"timeOfDay,omitempty"`
	DayOfMonth           *int                  `json:"dayOfMonth,omitempty"`
	DayOfWeekForWeekly   *DayOfWeek            `json:"dayOfWeekForWeekly,omitempty"`
}

// SendToEmail controls which reports are emailed to the project owner.
type SendToEmail struct {
	General bool `json:"general"`
	History bool `json:"history"`
}

// CompetitorRequest is a competitor URL with its URL-matching accuracy. It is
// reused as the competitor entry in ProjectDetailResponse.
type CompetitorRequest struct {
	URL      string   `json:"url"`
	Accuracy Accuracy `json:"accuracy"`
}

// SearchParamRequest is a check parameter in a create/update request. The region
// is sent under "region" (the detail response exposes it as "regionId"). A nil Id
// (or empty Guid) generates a new parameter.
type SearchParamRequest struct {
	ID               *string          `json:"id,omitempty"`
	Device           Device           `json:"device"`
	Top              Top              `json:"top"`
	SearchSystem     SearchSystem     `json:"searchSystem"`
	Region           string           `json:"region"`
	Language         Language         `json:"language"`
	SearchDomainType SearchDomainType `json:"searchDomainType"`
	IsEnabled        bool             `json:"isEnabled"`
}

// SearchParamResponse is a check parameter in the project detail response. Its
// enum-typed fields are serialized as raw ints; the region is exposed as
// "regionId" (vs "region" in SearchParamRequest).
type SearchParamResponse struct {
	ID               string `json:"id"`
	RegionID         string `json:"regionId"`
	Device           int    `json:"device"`
	SearchSystem     int    `json:"searchSystem"`
	Top              int    `json:"top"`
	SearchDomainType int    `json:"searchDomainType"`
	Language         int    `json:"language"`
	IsEnabled        bool   `json:"isEnabled"`
}

// PhraseResponse is a project phrase with its position history. Note the id is an
// int (not a Guid).
type PhraseResponse struct {
	ID        int           `json:"id"`
	Phrase    string        `json:"phrase"`
	Tag       *string       `json:"tag"`
	TargetURL *string       `json:"targetUrl"`
	Group     *string       `json:"group"`
	History   []HistoryItem `json:"history"`
}

// CreateProjectRequest creates a project from a previously uploaded phrase draft.
// Phrases are taken from the draft referenced by DraftProjectID, not from this
// body. At least one parameter is required. RunAfterCreation starts a position
// check immediately after creation.
type CreateProjectRequest struct {
	Name                 string               `json:"name"`
	URL                  string               `json:"url"`
	FolderID             *string              `json:"folderId,omitempty"`
	Accuracy             Accuracy             `json:"accuracy"`
	Competitors          []CompetitorRequest  `json:"competitors"`
	Scheduler            Scheduler            `json:"scheduler"`
	Params               []SearchParamRequest `json:"params"`
	ActiveParameterID    *string              `json:"activeParameterId,omitempty"`
	SendToEmail          SendToEmail          `json:"sendToEmail"`
	FrequencyTypes       []Syntax             `json:"frequencyTypes"`
	SearchSystemServices bool                 `json:"searchSystemServices"`
	CollectContextAdv    bool                 `json:"collectContextAdv"`
	RunAfterCreation     bool                 `json:"runAfterCreation"`
	DraftProjectID       string               `json:"draftProjectId"`
}

// UpdateProjectRequest updates an existing project. Unlike CreateProjectRequest it
// has no RunAfterCreation or DraftProjectID: phrases are left untouched. Updating a
// project resets its stored job status and progress and rewrites access records to
// owner-only.
type UpdateProjectRequest struct {
	Name                 string               `json:"name"`
	URL                  string               `json:"url"`
	FolderID             *string              `json:"folderId,omitempty"`
	Accuracy             Accuracy             `json:"accuracy"`
	Competitors          []CompetitorRequest  `json:"competitors"`
	Scheduler            Scheduler            `json:"scheduler"`
	Params               []SearchParamRequest `json:"params"`
	ActiveParameterID    *string              `json:"activeParameterId,omitempty"`
	SendToEmail          SendToEmail          `json:"sendToEmail"`
	FrequencyTypes       []Syntax             `json:"frequencyTypes"`
	SearchSystemServices bool                 `json:"searchSystemServices"`
	CollectContextAdv    bool                 `json:"collectContextAdv"`
}

// DeleteProjectsRequest is the body of ProjectsService.Delete: the projects to
// soft-delete. An empty list yields a 400. The caller needs the Edit right on every
// project, and only projects the caller owns are actually hidden.
type DeleteProjectsRequest struct {
	ProjectIds []string `json:"projectIds"`
}

// ValidateStepRequest validates one project-wizard step without saving. Step
// selects which validation blocks run (StepNone/StepLast run full validation).
// IsNew=true enables the create-wizard checks (phrases, name uniqueness).
type ValidateStepRequest struct {
	Step    Step                 `json:"step"`
	Project CreateProjectRequest `json:"project"`
	IsNew   bool                 `json:"isNew"`
}

// ProjectDetailResponse is the full project state returned by Create, Get and
// Update, suitable for rendering the edit form. The folder id is exposed under
// "folderId" (vs "folder" in the short response), and JobStatus here is the stored
// status (not session-corrected).
type ProjectDetailResponse struct {
	ID                   string                    `json:"id"`
	Name                 string                    `json:"name"`
	URL                  string                    `json:"url"`
	FolderID             *string                   `json:"folderId"`
	JobStatus            JobStatus                 `json:"jobStatus"`
	Progress             int                       `json:"progress"`
	IsPublic             bool                      `json:"isPublic"`
	DateCreated          time.Time                 `json:"dateCreated"`
	Accuracy             Accuracy                  `json:"accuracy"`
	Params               []SearchParamResponse     `json:"params"`
	ActiveParameterID    *string                   `json:"activeParameterId"`
	Competitors          []CompetitorRequest       `json:"competitors"`
	Scheduler            Scheduler                 `json:"scheduler"`
	SendToEmail          SendToEmail               `json:"sendToEmail"`
	FrequencyTypes       []Syntax                  `json:"frequencyTypes"`
	SearchSystemServices bool                      `json:"searchSystemServices"`
	CollectContextAdv    bool                      `json:"collectContextAdv"`
	Phrases              []PhraseResponse          `json:"phrases"`
	ProjectInfo          *ProjectInfoShortResponse `json:"projectInfo"`
}

// List returns a paged, filtered list of projects the current user can access,
// newest first. A nil filter uses server defaults. This endpoint does not support
// anonymous public mode.
func (s *ProjectsService) List(ctx context.Context, filter *ProjectListFilter) (*PagedResult[ProjectShortResponse], error) {
	var out PagedResult[ProjectShortResponse]
	if err := s.client.do(ctx, http.MethodGet, "/Projects", filter.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Create creates a project from the phrase draft referenced by req.DraftProjectID
// and returns its full detail. The new project starts paused; set RunAfterCreation
// to start a position check immediately.
func (s *ProjectsService) Create(ctx context.Context, req CreateProjectRequest) (*ProjectDetailResponse, error) {
	var out ProjectDetailResponse
	if err := s.client.do(ctx, http.MethodPost, "/Projects", nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Get returns the full detail of the project identified by projectID. With
// WithPublicMode the project can be read anonymously when it is public (403
// otherwise).
func (s *ProjectsService) Get(ctx context.Context, projectID string) (*ProjectDetailResponse, error) {
	var out ProjectDetailResponse
	if err := s.client.do(ctx, http.MethodGet, fmt.Sprintf("/Projects/%s", projectID), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Update replaces the configuration of the project identified by projectID and
// returns its full detail. Phrases are not affected; the owner does not change.
func (s *ProjectsService) Update(ctx context.Context, projectID string, req UpdateProjectRequest) (*ProjectDetailResponse, error) {
	var out ProjectDetailResponse
	if err := s.client.do(ctx, http.MethodPut, fmt.Sprintf("/Projects/%s", projectID), nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete soft-deletes the projects listed in req. The list must be non-empty and
// the caller needs the Edit right on every project; only owned projects are hidden.
func (s *ProjectsService) Delete(ctx context.Context, req DeleteProjectsRequest) error {
	return s.client.do(ctx, http.MethodDelete, "/Projects", nil, req, nil)
}

// ValidateStep server-validates one wizard step without saving anything, returning
// nil when the data is valid or an *APIError (400) with a human-readable message.
func (s *ProjectsService) ValidateStep(ctx context.Context, req ValidateStepRequest) error {
	return s.client.do(ctx, http.MethodPost, "/Projects/validate-step", nil, req, nil)
}
