package serpsu25

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// PhraseHistoryItem is one point of a phrase's relevant-URL history, returned by
// Phrases.RelevantHistory. The server emits one of two shapes that differ only by
// their date fields and carry no type discriminator: when duplicates are shown
// each item is a single snapshot (Date set, DateFrom/DateTo nil); when duplicates
// are collapsed each item is an interval (DateFrom/DateTo set, Date nil). All
// three date fields are therefore optional here.
type PhraseHistoryItem struct {
	RelevantURL *string `json:"relevantUrl,omitempty"`
	Position    int     `json:"position"`
	Date        *Date   `json:"date,omitempty"`
	DateFrom    *Date   `json:"dateFrom,omitempty"`
	DateTo      *Date   `json:"dateTo,omitempty"`
}

// PhraseHistoryReportResponse is the relevant-URL history of a single phrase for
// one search parameter (search engine + region + TOP + device), returned by
// Phrases.RelevantHistory. Phrase and TargetURL are nil when the phrase is not
// found or the requested period has no snapshots. TotalCount is the count before
// pagination.
type PhraseHistoryReportResponse struct {
	PhraseID   int                 `json:"phraseId"`
	Phrase     *string             `json:"phrase"`
	TargetURL  *string             `json:"targetUrl"`
	History    []PhraseHistoryItem `json:"history"`
	TotalCount int                 `json:"totalCount"`
}

// RemovePhrasesRequest is the body of Phrases.Delete: the ids of the phrases to
// soft-delete (hide). Note the JSON key is "phrasesIds". The operation is
// idempotent: unknown or foreign ids are silently ignored.
type RemovePhrasesRequest struct {
	PhrasesIds []int `json:"phrasesIds"`
}

// UpdatePhraseRequest is the body of Phrases.Update. It fully overwrites exactly
// the tag, target URL and group of a phrase (the phrase text is not changed); a
// nil pointer is omitted, but sending an explicit empty string clears the field.
type UpdatePhraseRequest struct {
	Tag       *string `json:"tag,omitempty"`
	TargetURL *string `json:"targetUrl,omitempty"`
	Group     *string `json:"group,omitempty"`
}

// RelevantHistoryOptions are the optional query parameters of Phrases.RelevantHistory.
// A nil *RelevantHistoryOptions, or any nil field, omits that parameter and lets the
// server apply its default: full date range, Page 1, PageSize 50, HideDuplicates false.
// When HideDuplicates is true the server collapses consecutive identical RelevantURL
// values into intervals, so history items carry DateFrom/DateTo instead of Date.
type RelevantHistoryOptions struct {
	DateFrom       *time.Time // lower bound on snapshot date (query "dateFrom")
	DateTo         *time.Time // upper bound on snapshot date (query "dateTo")
	Page           *int       // 1-based page, default 1 (query "page")
	PageSize       *int       // page size, default 50 (query "pageSize")
	HideDuplicates *bool      // collapse identical consecutive URLs into intervals (query "hideDuplicates")
}

// RelevantHistory returns the relevant-URL position history of a single phrase for
// the given search parameter (search engine + region + TOP + device). The search
// parameter must belong to the project's search context, otherwise the API returns
// 404. opts may be nil to use server defaults (see RelevantHistoryOptions). With
// WithPublicMode this can be read anonymously for public projects. The result is empty
// (TotalCount 0, nil Phrase/TargetURL) when the phrase is not found or the period has
// no snapshots.
func (s *PhrasesService) RelevantHistory(ctx context.Context, projectID string, phraseID int, searchParameterID string, opts *RelevantHistoryOptions) (*PhraseHistoryReportResponse, error) {
	q := url.Values{}
	q.Set("searchParameterId", searchParameterID)
	if opts != nil {
		if opts.DateFrom != nil {
			q.Set("dateFrom", opts.DateFrom.Format(time.RFC3339))
		}
		if opts.DateTo != nil {
			q.Set("dateTo", opts.DateTo.Format(time.RFC3339))
		}
		if opts.Page != nil {
			q.Set("page", strconv.Itoa(*opts.Page))
		}
		if opts.PageSize != nil {
			q.Set("pageSize", strconv.Itoa(*opts.PageSize))
		}
		if opts.HideDuplicates != nil {
			q.Set("hideDuplicates", strconv.FormatBool(*opts.HideDuplicates))
		}
	}
	path := fmt.Sprintf("/projects/%s/phrases/%s/relevant-history", projectID, strconv.Itoa(phraseID))
	var out PhraseHistoryReportResponse
	if err := s.client.do(ctx, http.MethodGet, path, q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Export generates an XLSX of the project's visible phrases (phrase, tag, group,
// target URL) and returns a temporary pre-signed download URL (~15 min TTL). Each
// call produces a new file; the URL expires, so re-export when needed. Requires an
// authenticated user with Edit permission.
func (s *PhrasesService) Export(ctx context.Context, projectID string) (*FileURLResponse, error) {
	var out FileURLResponse
	if err := s.client.do(ctx, http.MethodGet, fmt.Sprintf("/projects/%s/phrases/export", projectID), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete soft-deletes (hides) the phrases listed in req, preserving their position
// history. It is idempotent: unknown or foreign ids are silently ignored and never
// produce a 404. Requires Edit permission.
func (s *PhrasesService) Delete(ctx context.Context, projectID string, req RemovePhrasesRequest) error {
	return s.client.do(ctx, http.MethodDelete, fmt.Sprintf("/projects/%s/phrases", projectID), nil, req, nil)
}

// Update fully overwrites the tag, target URL and group of the phrase identified by
// phraseID; the phrase text itself is not changed. It returns an *APIError (404)
// when the phrase does not exist, is foreign, or is already hidden. Requires Edit
// permission.
func (s *PhrasesService) Update(ctx context.Context, projectID string, phraseID int, req UpdatePhraseRequest) error {
	path := fmt.Sprintf("/projects/%s/phrases/%s", projectID, strconv.Itoa(phraseID))
	return s.client.do(ctx, http.MethodPut, path, nil, req, nil)
}
