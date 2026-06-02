package serpsu25

import (
	"strings"
	"time"
)

// PagedResult is the standard paged list envelope: a page of items plus the
// total number of matching items before pagination.
type PagedResult[T any] struct {
	Items      []T `json:"items"`
	TotalCount int `json:"totalCount"`
}

// FileURLResponse is returned by export/download endpoints: a temporary
// pre-signed URL to the generated file (~15 min TTL). The file body is not returned.
type FileURLResponse struct {
	URL string `json:"url"`
}

const apiDateLayout = "02.01.2006 15:04:05"

// Date is an API timestamp. The backend serializes timestamps inconsistently —
// ISO-8601 with a timezone, ISO-8601 without one (e.g. "2026-06-02T14:20:20.30"),
// or its legacy "dd.MM.yyyy HH:mm:ss" format — so Date reads all of them. It writes
// ISO-8601 (RFC3339), which the backend accepts on input, so a Date that is read
// from a response and sent back in a request round-trips correctly.
type Date struct {
	t time.Time
}

// NewDate wraps a time.Time as a Date.
func NewDate(t time.Time) Date { return Date{t: t} }

// Time returns the underlying time.Time.
func (d Date) Time() time.Time { return d.t }

func (d Date) MarshalJSON() ([]byte, error) {
	b := make([]byte, 0, len(time.RFC3339Nano)+2)
	b = append(b, '"')
	b = d.t.AppendFormat(b, time.RFC3339Nano)
	b = append(b, '"')
	return b, nil
}

func (d *Date) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), `"`)
	if s == "" || s == "null" {
		d.t = time.Time{}
		return nil
	}
	if t, err := time.Parse(apiDateLayout, s); err == nil {
		d.t = t
		return nil
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04:05"} {
		if t, err := time.Parse(layout, s); err == nil {
			d.t = t
			return nil
		}
	}
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return err
	}
	d.t = t
	return nil
}

// ReportParameterView is a project check parameter as exposed in report headers
// and project details. Several enum-typed fields are serialized as raw ints here:
// device (0=All,1=Desktop,2=Phone,3=Tablet), searchSystem (0=Yandex,1=Google),
// top (raw depth 10/50/100), language and searchDomainType (their enum ordinals).
type ReportParameterView struct {
	ID               string `json:"id"`
	RegionID         string `json:"regionId"`
	RegionName       string `json:"regionName"`
	Device           int    `json:"device"`
	SearchSystem     int    `json:"searchSystem"`
	Top              int    `json:"top"`
	IsEnabled        bool   `json:"isEnabled"`
	Language         int    `json:"language"`
	SearchDomainType int    `json:"searchDomainType"`
}

// HistoryItem is a single position-history point for a phrase.
type HistoryItem struct {
	Date        Date    `json:"date"`
	Position    *int    `json:"position"`
	RelevantURL *string `json:"relevantUrl"`
}
