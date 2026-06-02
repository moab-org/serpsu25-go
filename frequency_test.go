package serpsu25

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFrequency_Preview(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v2/projects/p-1/phrases/frequency/preview" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		field, name, content := readUploadedFile(t, r)
		if field != "file" || name != "freq.xlsx" || content != "XLSX" {
			t.Fatalf("field=%q name=%q content=%q", field, name, content)
		}
		io.WriteString(w, `{
			"mapping":{
				"phraseColumn":1,
				"phraseColumnHeader":"Phrase",
				"frequencyColumns":{
					"Quotes":{"columnNumber":2,"header":"\"freq\""},
					"NoQuotes":{"columnNumber":3,"header":"base freq"}
				},
				"unknownColumns":["misc"]
			},
			"totalRows":42,
			"sample":[
				{"phrase":"red shoes","frequencies":{"Базовая":1000,"Фразовая":250}},
				{"phrase":"blue hat","frequencies":{"Базовая":50}}
			],
			"availableRegions":[
				{"id":"r-1","name":"Moscow"},
				{"id":"r-2","name":"SPb"}
			]
		}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	out, err := c.Frequency.Preview(t.Context(), "p-1", "freq.xlsx", strings.NewReader("XLSX"))
	if err != nil {
		t.Fatal(err)
	}
	if out.TotalRows != 42 {
		t.Fatalf("totalRows=%d", out.TotalRows)
	}
	if out.Mapping.PhraseColumn != 1 || out.Mapping.PhraseColumnHeader != "Phrase" {
		t.Fatalf("mapping=%+v", out.Mapping)
	}
	q, ok := out.Mapping.FrequencyColumns["Quotes"]
	if !ok || q.ColumnNumber != 2 || q.Header != `"freq"` {
		t.Fatalf("frequencyColumns[Quotes]=%+v ok=%v", q, ok)
	}
	if len(out.Mapping.UnknownColumns) != 1 || out.Mapping.UnknownColumns[0] != "misc" {
		t.Fatalf("unknownColumns=%v", out.Mapping.UnknownColumns)
	}
	if len(out.Sample) != 2 {
		t.Fatalf("sample len=%d", len(out.Sample))
	}
	if out.Sample[0].Phrase != "red shoes" || out.Sample[0].Frequencies["Базовая"] != 1000 {
		t.Fatalf("sample[0]=%+v", out.Sample[0])
	}
	if out.Sample[0].Frequencies["Фразовая"] != 250 {
		t.Fatalf("sample[0] phrasal=%d", out.Sample[0].Frequencies["Фразовая"])
	}
	if len(out.AvailableRegions) != 2 || out.AvailableRegions[0].ID != "r-1" || out.AvailableRegions[1].Name != "SPb" {
		t.Fatalf("availableRegions=%+v", out.AvailableRegions)
	}
}

func TestFrequency_Upload(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v2/projects/p-1/phrases/frequency/upload" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		if got := r.URL.Query().Get("regionId"); got != "r-1" {
			t.Fatalf("regionId=%q", got)
		}
		field, name, content := readUploadedFile(t, r)
		if field != "file" || name != "freq.xlsx" || content != "XLSX" {
			t.Fatalf("field=%q name=%q content=%q", field, name, content)
		}
		io.WriteString(w, `{
			"importedRows":42,
			"matchedPhrases":40,
			"subChecksUpdated":5,
			"newFrequencyEntries":120,
			"skippedAlreadyExisted":80,
			"unknownPhrases":["foo","bar"]
		}`)
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	out, err := c.Frequency.Upload(t.Context(), "p-1", "freq.xlsx", strings.NewReader("XLSX"), "r-1")
	if err != nil {
		t.Fatal(err)
	}
	if out.ImportedRows != 42 || out.MatchedPhrases != 40 || out.SubChecksUpdated != 5 {
		t.Fatalf("out=%+v", out)
	}
	if out.NewFrequencyEntries != 120 || out.SkippedAlreadyExisted != 80 {
		t.Fatalf("out=%+v", out)
	}
	if len(out.UnknownPhrases) != 2 || out.UnknownPhrases[0] != "foo" || out.UnknownPhrases[1] != "bar" {
		t.Fatalf("unknownPhrases=%v", out.UnknownPhrases)
	}
}
