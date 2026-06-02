package serpsu25

import (
	"encoding/json"
	"testing"
)

func TestPagedResult_Decode(t *testing.T) {
	type item struct {
		ID string `json:"id"`
	}
	var p PagedResult[item]
	if err := json.Unmarshal([]byte(`{"items":[{"id":"a"},{"id":"b"}],"totalCount":42}`), &p); err != nil {
		t.Fatal(err)
	}
	if p.TotalCount != 42 || len(p.Items) != 2 || p.Items[1].ID != "b" {
		t.Fatalf("unexpected: %+v", p)
	}
}

func TestFileURLResponse_Decode(t *testing.T) {
	var f FileURLResponse
	if err := json.Unmarshal([]byte(`{"url":"https://minio/x.xlsx?sig=1"}`), &f); err != nil {
		t.Fatal(err)
	}
	if f.URL != "https://minio/x.xlsx?sig=1" {
		t.Fatalf("url=%q", f.URL)
	}
}

func TestReportParameterView_Decode(t *testing.T) {
	var v ReportParameterView
	body := `{"id":"p1","regionId":"r1","regionName":"Москва","device":2,"searchSystem":1,"top":100,"isEnabled":true,"language":1,"searchDomainType":0}`
	if err := json.Unmarshal([]byte(body), &v); err != nil {
		t.Fatal(err)
	}
	if v.ID != "p1" || v.RegionName != "Москва" || v.Device != 2 || v.SearchSystem != 1 || v.Top != 100 || !v.IsEnabled {
		t.Fatalf("unexpected: %+v", v)
	}
}

func TestHistoryItem_Decode(t *testing.T) {
	var h HistoryItem
	if err := json.Unmarshal([]byte(`{"date":"01.06.2026 00:00:00","position":null,"relevantUrl":null}`), &h); err != nil {
		t.Fatal(err)
	}
	if h.Position != nil || h.RelevantURL != nil {
		t.Fatalf("want nils: %+v", h)
	}
	if h.Date.Time().Year() != 2026 || h.Date.Time().Month() != 6 || h.Date.Time().Day() != 1 {
		t.Fatalf("date=%v", h.Date.Time())
	}
	var h2 HistoryItem
	if err := json.Unmarshal([]byte(`{"date":"01.06.2026 12:30:45","position":7,"relevantUrl":"https://x"}`), &h2); err != nil {
		t.Fatal(err)
	}
	if h2.Position == nil || *h2.Position != 7 || h2.RelevantURL == nil || *h2.RelevantURL != "https://x" {
		t.Fatalf("unexpected: %+v", h2)
	}
}

func TestDate_RoundTrip(t *testing.T) {
	var d Date
	if err := json.Unmarshal([]byte(`"15.03.2026 09:08:07"`), &d); err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(d)
	if err != nil || string(b) != `"15.03.2026 09:08:07"` {
		t.Fatalf("got %s err=%v", b, err)
	}
	// ISO-8601 read fallback (legacy data).
	var d2 Date
	if err := json.Unmarshal([]byte(`"2026-03-15T09:08:07Z"`), &d2); err != nil || d2.Time().Year() != 2026 {
		t.Fatalf("iso fallback failed: %v err=%v", d2.Time(), err)
	}
}
