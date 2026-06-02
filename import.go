package serpsu25

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// PhraseImportSummaryResponse summarises the change preview of an uploaded import
// file: how many phrases will be added, hidden, updated, restored or left
// unchanged, plus any position-history dates detected in the file. It is returned
// by UploadFile/UploadExcel and embedded in ActiveImportResponse. HistoryDateFrom
// and HistoryDateTo are ISO-8601 timestamps (not the custom dd.MM.yyyy format) and
// are nil when the file carries no position history.
type PhraseImportSummaryResponse struct {
	TotalProcessed   int        `json:"totalProcessed"`
	ToAdd            int        `json:"toAdd"`
	ToDelete         int        `json:"toDelete"`
	ToUpdate         int        `json:"toUpdate"`
	ToRestored       int        `json:"toRestored"`
	Unchanged        int        `json:"unchanged"`
	InvalidCount     int        `json:"invalidCount"`
	HistoryDateCount int        `json:"historyDateCount"`
	HistoryDateFrom  *time.Time `json:"historyDateFrom,omitempty"`
	HistoryDateTo    *time.Time `json:"historyDateTo,omitempty"`
}

// ActiveImportResponse describes the active, unfinished import draft of a project:
// the .xlsx draft file name and its change summary, or nil values when there is no
// active import. It does not report manual drafts (those have no .xlsx file name).
type ActiveImportResponse struct {
	FileName *string                      `json:"fileName"`
	Summary  *PhraseImportSummaryResponse `json:"summary"`
}

// DiffValueString carries the old and new value of a single phrase field (tag,
// target URL or group) in an import diff row, together with whether it changed.
type DiffValueString struct {
	OldValue  *string `json:"oldValue"`
	NewValue  *string `json:"newValue"`
	IsChanged bool    `json:"isChanged"`
}

// PhraseImportDiffResponse is one row of an import diff preview: the existing phrase
// id (nil for an added phrase), the phrase text, the per-row change kind (Status
// holds an ImportChangeType value: 0=Unchanged, 1=Added, 2=Deleted, 3=Modified,
// 4=Restored), and the old/new diff of its tag, target URL and group.
type PhraseImportDiffResponse struct {
	PhraseID  *int            `json:"phraseId"`
	Phrase    string          `json:"phrase"`
	Status    int             `json:"status"`
	Tag       DiffValueString `json:"tag"`
	TargetURL DiffValueString `json:"targetUrl"`
	Group     DiffValueString `json:"group"`
}

// ImportDiffRequest is the body of Diff: which draft file to compare (FileName),
// plus paging, sorting and filtering of the resulting diff rows. Statuses filters
// by change kind and is serialized as an array of ints (0..4).
type ImportDiffRequest struct {
	Page           int                `json:"page"`
	PageSize       int                `json:"pageSize"`
	SortBy         *string            `json:"sortBy,omitempty"`
	SortDescending bool               `json:"sortDescending"`
	Statuses       []ImportChangeType `json:"statuses,omitempty"`
	SearchTerm     *string            `json:"searchTerm,omitempty"`
	Tags           []string           `json:"tags,omitempty"`
	TargetUrls     []string           `json:"targetUrls,omitempty"`
	Groups         []string           `json:"groups,omitempty"`
	FileName       string             `json:"fileName"`
	ShowErrorsOnly bool               `json:"showErrorsOnly"`
}

// ImportFileRequest is the body of Apply and PromoteToManual: the draft file name
// to act on, plus (for Apply only) an optional target check-setting id used to
// materialise the file's position history.
type ImportFileRequest struct {
	FileName             string  `json:"fileName"`
	TargetProjectParamID *string `json:"targetProjectParamId,omitempty"`
}

// AddPhrasesRequest is the body of AddManual and Append: the list of phrase lines
// to add. Send a non-nil array.
type AddPhrasesRequest struct {
	Lines []string `json:"lines"`
}

// AppendPhrasesResponse is returned by Append: how many phrases were actually added
// (duplicates and already-present phrases are skipped).
type AppendPhrasesResponse struct {
	Added int `json:"added"`
}

// CancelImportRequest is the body of Cancel: the draft file name to delete. Pass the
// project id as the file name to cancel a manual draft.
type CancelImportRequest struct {
	FileName string `json:"fileName"`
}

// UploadedLine is a single draft phrase row in the import staging layer. Status is
// the int-serialized PhraseStatus (0=New, 1=Exists); CreatedAt is ISO-8601; on PUT
// the server overwrites UserId and ProjectId to the caller and project.
type UploadedLine struct {
	ID        int64         `json:"id"`
	UserID    string        `json:"userId"`
	ProjectID string        `json:"projectId"`
	FileName  *string       `json:"fileName"`
	Phrase    string        `json:"phrase"`
	Tag       *string       `json:"tag"`
	TargetURL *string       `json:"targetUrl"`
	Group     *string       `json:"group"`
	Status    PhraseStatus  `json:"status"`
	CreatedAt time.Time     `json:"createdAt"`
	PhraseID  *int          `json:"phraseId"`
	History   []HistoryItem `json:"history"`
}

// UploadedLinesResponse is the manual-channel draft listing returned by
// UploadedLines: the page of draft rows and the total count after filtering.
type UploadedLinesResponse struct {
	Phrases       []UploadedLine `json:"phrases"`
	FilteredCount int            `json:"filteredCount"`
}

// UploadedLinesQuery holds the optional paging and filter parameters of
// UploadedLines. The zero value lists the first page (the server defaults to
// pageNo 1, pageSize 10); Status filters by phrase status when set.
type UploadedLinesQuery struct {
	PageNo   int
	PageSize int
	Search   string
	Status   *PhraseStatus
}

func (q UploadedLinesQuery) values() url.Values {
	v := url.Values{}
	if q.PageNo != 0 {
		v.Set("pageNo", strconv.Itoa(q.PageNo))
	}
	if q.PageSize != 0 {
		v.Set("pageSize", strconv.Itoa(q.PageSize))
	}
	if q.Search != "" {
		v.Set("search", q.Search)
	}
	if q.Status != nil {
		v.Set("status", strconv.Itoa(int(*q.Status)))
	}
	return v
}

func (s *PhrasesImportService) base(projectID string) string {
	return fmt.Sprintf("/projects/%s/phrases/import", projectID)
}

// Active returns the project's active, unfinished .xlsx import draft and its change
// summary, or an ActiveImportResponse with nil fields when there is none. It is
// read-only and does not report manual drafts.
func (s *PhrasesImportService) Active(ctx context.Context, projectID string) (*ActiveImportResponse, error) {
	var out ActiveImportResponse
	if err := s.client.do(ctx, http.MethodGet, s.base(projectID)+"/active", nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UploadFile uploads an .xlsx file (multipart form field "file"), parses it into
// draft rows, dedups and matches them against existing phrases, and returns the
// change summary. The live phrases table is not touched until Apply.
func (s *PhrasesImportService) UploadFile(ctx context.Context, projectID, fileName string, r io.Reader) (*PhraseImportSummaryResponse, error) {
	var out PhraseImportSummaryResponse
	if err := s.client.doMultipart(ctx, s.base(projectID)+"/upload/file", nil, fileName, r, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UploadExcel is an alias of UploadFile that never imports position history (the
// allowPositions flag is forced off). A file containing position-history columns is
// rejected with a 400.
func (s *PhrasesImportService) UploadExcel(ctx context.Context, projectID, fileName string, r io.Reader) (*PhraseImportSummaryResponse, error) {
	var out PhraseImportSummaryResponse
	if err := s.client.doMultipart(ctx, s.base(projectID)+"/upload/excel", nil, fileName, r, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UploadTopvisor uploads an .xlsx file through the same pipeline as UploadFile
// (without position history) but returns no summary; fetch it afterwards with
// Active.
func (s *PhrasesImportService) UploadTopvisor(ctx context.Context, projectID, fileName string, r io.Reader) error {
	return s.client.doMultipart(ctx, s.base(projectID)+"/upload/topvisor", nil, fileName, r, nil)
}

// Diff returns a paged preview of the differences between an uploaded draft file and
// the project's current visible phrases, with per-row change kinds and old/new
// values. It is read-only; apply the changes with Apply.
func (s *PhrasesImportService) Diff(ctx context.Context, projectID string, req ImportDiffRequest) (*PagedResult[PhraseImportDiffResponse], error) {
	var out PagedResult[PhraseImportDiffResponse]
	if err := s.client.do(ctx, http.MethodPost, s.base(projectID)+"/diff", nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Apply commits an uploaded draft to the live phrases table: it inserts new phrases,
// updates changed ones, restores hidden matches and hides phrases absent from the
// file, optionally materialising position history into the target check-setting.
// It returns the API's opaque result string. Requires Edit permission.
func (s *PhrasesImportService) Apply(ctx context.Context, projectID string, req ImportFileRequest) (string, error) {
	return s.client.doString(ctx, http.MethodPost, s.base(projectID)+"/apply", nil, req)
}

// Append additively inserts the given phrases without touching existing ones: it
// normalises and dedups the input, keeps only phrases not already present, and
// returns how many were added. Requires Edit permission.
func (s *PhrasesImportService) Append(ctx context.Context, projectID string, req AddPhrasesRequest) (*AppendPhrasesResponse, error) {
	var out AppendPhrasesResponse
	if err := s.client.do(ctx, http.MethodPost, s.base(projectID)+"/append", nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// PromoteToManual moves all draft rows of the given .xlsx file onto the manual
// channel (their file name becomes the project id) so they survive past the import
// cleanup and appear in UploadedLines. Only req.FileName is used.
func (s *PhrasesImportService) PromoteToManual(ctx context.Context, projectID string, req ImportFileRequest) error {
	return s.client.do(ctx, http.MethodPost, s.base(projectID)+"/promote-to-manual", nil, req, nil)
}

// AddManual creates manual draft rows (Status=New) for the given phrase lines on the
// manual channel, without touching the live phrases table. The rows appear in
// UploadedLines but not in Active.
func (s *PhrasesImportService) AddManual(ctx context.Context, projectID string, req AddPhrasesRequest) error {
	return s.client.do(ctx, http.MethodPost, s.base(projectID), nil, req, nil)
}

// UploadedLines lists the project's manual-channel draft rows, paged and filtered by
// the given query. It is read-only and does not include raw .xlsx import drafts.
func (s *PhrasesImportService) UploadedLines(ctx context.Context, projectID string, q UploadedLinesQuery) (*UploadedLinesResponse, error) {
	var out UploadedLinesResponse
	if err := s.client.do(ctx, http.MethodGet, s.base(projectID)+"/uploaded-lines", q.values(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Cancel deletes the caller's draft rows for the given file name and cancels the
// import cleanup timer. Pass the project id as the file name to cancel a manual
// draft. The live phrases table is not affected.
func (s *PhrasesImportService) Cancel(ctx context.Context, projectID string, req CancelImportRequest) error {
	return s.client.do(ctx, http.MethodDelete, s.base(projectID), nil, req, nil)
}

// UpdateUploadedLine edits a single draft row (e.g. its tag, target URL or group)
// identified by line.ID. The server forces the row's UserId and ProjectId to the
// caller and project; updating a row the caller does not own is a silent no-op.
func (s *PhrasesImportService) UpdateUploadedLine(ctx context.Context, projectID string, line UploadedLine) error {
	return s.client.do(ctx, http.MethodPut, s.base(projectID)+"/uploaded-lines", nil, line, nil)
}

// DeleteUploadedLines deletes the caller's draft rows with the given ids, regardless
// of channel. An empty slice is a no-op; rows the caller does not own are not
// deleted.
func (s *PhrasesImportService) DeleteUploadedLines(ctx context.Context, projectID string, ids []int) error {
	return s.client.do(ctx, http.MethodDelete, s.base(projectID)+"/uploaded-lines", nil, ids, nil)
}
