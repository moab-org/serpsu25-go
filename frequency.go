package serpsu25

import (
	"context"
	"fmt"
	"io"
	"net/url"
)

// FrequencyColumnInfo describes one recognized frequency column in an uploaded
// xlsx file: its 1-based column number and its original header text.
type FrequencyColumnInfo struct {
	ColumnNumber int    `json:"columnNumber"`
	Header       string `json:"header"`
}

// FrequencyColumnMapping is the recognized structure of an uploaded frequency
// file. PhraseColumn/PhraseColumnHeader identify the phrase column. FrequencyColumns
// is keyed by the Syntax enum NAME (NoQuotes, Quotes, QuotesExclamation, Brackets,
// BracketsExclamation, BracketsQuotesExclamation). UnknownColumns lists headers that
// were recognized as neither the phrase column nor a frequency column.
type FrequencyColumnMapping struct {
	PhraseColumn       int                            `json:"phraseColumn"`
	PhraseColumnHeader string                         `json:"phraseColumnHeader"`
	FrequencyColumns   map[string]FrequencyColumnInfo `json:"frequencyColumns"`
	UnknownColumns     []string                       `json:"unknownColumns"`
}

// FrequencyImportSampleRow is one preview row of a frequency file. Frequencies is
// keyed by the human-readable Russian Syntax label (Базовая, Фразовая, Точная,
// Скобки, Скобки!, [!Скобки!]) — a different key convention from
// FrequencyColumnMapping.FrequencyColumns — and the value is the frequency.
type FrequencyImportSampleRow struct {
	Phrase      string           `json:"phrase"`
	Frequencies map[string]int64 `json:"frequencies"`
}

// ProjectRegionDto is a region of the project that already has checks and is a
// candidate for the regionId of Upload.
type ProjectRegionDto struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// FrequencyImportPreviewResponse is the dry-run result of Preview: the recognized
// column mapping, the number of recognized data rows, the first sample rows, and the
// project regions eligible to receive the frequencies on Upload.
type FrequencyImportPreviewResponse struct {
	Mapping          FrequencyColumnMapping     `json:"mapping"`
	TotalRows        int                        `json:"totalRows"`
	Sample           []FrequencyImportSampleRow `json:"sample"`
	AvailableRegions []ProjectRegionDto         `json:"availableRegions"`
}

// FrequencyImportApplyResponse reports the outcome of Upload: how many rows the file
// had, how many phrases were matched, how many sub-checks were updated during the
// Visibility recalculation, how many new frequency records were inserted, how many
// insert attempts were skipped as duplicates, and up to ten file phrases that were
// not found in the project.
type FrequencyImportApplyResponse struct {
	ImportedRows          int      `json:"importedRows"`
	MatchedPhrases        int      `json:"matchedPhrases"`
	SubChecksUpdated      int      `json:"subChecksUpdated"`
	NewFrequencyEntries   int      `json:"newFrequencyEntries"`
	SkippedAlreadyExisted int      `json:"skippedAlreadyExisted"`
	UnknownPhrases        []string `json:"unknownPhrases"`
}

func (s *FrequencyService) base(projectID string) string {
	return fmt.Sprintf("/projects/%s/phrases/frequency", projectID)
}

// Preview performs a dry run of a frequency import: it uploads an .xlsx file
// (multipart form field "file"), parses the first sheet in memory, recognizes the
// phrase and frequency columns, and returns the column mapping, the recognized row
// count, the first sample rows and the regions eligible for Upload. No data is
// written. Requires Edit permission; anonymous public mode is not supported.
func (s *FrequencyService) Preview(ctx context.Context, projectID, fileName string, r io.Reader) (*FrequencyImportPreviewResponse, error) {
	var out FrequencyImportPreviewResponse
	if err := s.client.doMultipart(ctx, s.base(projectID)+"/preview", nil, fileName, r, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Upload confirms a frequency import for the given region (regionID, required and
// non-empty): it re-uploads the same .xlsx file (multipart form field "file"),
// matches phrases by normalized text, broadcast-inserts the frequencies into all
// completed sub-checks of the region (idempotent) and recalculates Visibility,
// returning the import counters and up to ten unmatched phrases. Requires Edit
// permission; anonymous public mode is not supported.
func (s *FrequencyService) Upload(ctx context.Context, projectID, fileName string, r io.Reader, regionID string) (*FrequencyImportApplyResponse, error) {
	q := url.Values{}
	q.Set("regionId", regionID)
	var out FrequencyImportApplyResponse
	if err := s.client.doMultipart(ctx, s.base(projectID)+"/upload", q, fileName, r, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
