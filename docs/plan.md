# serpsu25-go — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a stdlib-only Go client library (`github.com/moab-org/serpsu25-go`) covering all 16 public areas (77 endpoints) of the Serp.Su V2 API, usable by third parties with zero external dependencies.

**Architecture:** One `Client` aggregating 16 thin service structs (one per API area). A single private `do/doMultipart/doString` core handles auth header (`X-ClientId`), JSON (un)marshalling, multipart uploads, and `GlobalErrorModel` → `*APIError` translation. Every public method takes `context.Context` and returns typed structs. Lists use a generic `PagedResult[T]`.

**Tech Stack:** Go 1.26, standard library only (`net/http`, `encoding/json`, `context`, `mime/multipart`, `net/url`, `io`, `bytes`, `strings`, `time`, `fmt`, `errors`). Tests: `testing` + `net/http/httptest` (no external test deps).

**Authoritative reference:** `docs/api-inventory.json` — exhaustive per-area inventory (77 endpoints, 146 DTOs with exact field names, C# types, JSON names, nullability, and behavior notes). Every struct/field in the service tasks is defined there; this plan gives signatures + the deterministic mapping rules below. `docs/design.md` — the approved design.

---

## C# → Go type mapping (apply uniformly in every service task)

Backend serializes JSON in **camelCase** globally. Each Go struct field gets `json:"<jsonName>"` using the `jsonName` from `api-inventory.json` (camelCase). Optional fields add `,omitempty`. Mapping:

| C# type | Go type | Notes |
|---|---|---|
| `Guid` | `string` | UUID as string |
| `Guid?` | `*string` | nil = omit/null |
| `Guid[]` / `List<Guid>` | `[]string` | |
| `int` | `int` | |
| `int?` | `*int` | |
| `int[]` | `[]int` | |
| `long` | `int64` | |
| `bool` | `bool` | |
| `bool?` | `*bool` | |
| `string` | `string` | request optional string → `*string` if `nullable:true`, else `,omitempty` |
| `DateTime` | `time.Time` | ISO-8601 |
| `DateTime?` | `*time.Time` | |
| `decimal` / `double` / `float` | `float64` | `double?` → `*float64` |
| `T[]` / `List<T>` / `IEnumerable<T>` | `[]T` | |
| `Dictionary<K,V>` | `map[K]V` | string keys stay string; Guid keys → `map[string]V` |
| enum (int on wire) | the typed Go enum from `enums.go` (underlying `int`) | |
| enum (string on wire) | the typed Go enum with String marshalling (see enums.go task) | inventory notes which enums are string-serialized (`ResumeMode`, `QuickFilter`, `EndpointType` dictionary keys) |
| nested DTO | nested Go struct (defined in the same service file, or `models.go` if shared across ≥2 areas) | |

**Naming:** Go exported `PascalCase` field names derived from the C# name; `json` tag = the inventory `jsonName`. Request structs: pointers (`*T`) for nullable/optional fields + `,omitempty`. Response structs: value types unless the field is genuinely nullable on the wire (then pointer).

**Shared DTOs** appearing in ≥2 areas (e.g. `PagedResult<T>`, `FileUrlResponse`, `SearchReportParameter`/`ReportParameterView`, `GlobalErrorModel`) go in `models.go`/`errors.go`, not per-service.

---

## File structure

```
serpsu25-go/
  go.mod              # module github.com/moab-org/serpsu25-go; go 1.26; (no require)
  doc.go              # package doc
  client.go           # Client, NewClient, Option, do/doMultipart/doString/doFile, decode
  errors.go           # APIError + parse
  enums.go            # all typed enum constants
  models.go           # PagedResult[T], FileURLResponse, shared entities
  folders.go projects.go meta.go phrases.go import.go frequency.go report.go
  charts.go snapshots.go export.go sessions.go members.go transfer.go
  sharelinks.go regions.go users.go
  *_test.go           # one test file per service + core
  example_test.go     # godoc examples
  README.md
```

---

## Task 0: Module scaffold

**Files:** Create `go.mod`, `doc.go`

- [ ] **Step 1: Create `go.mod`**
```
module github.com/moab-org/serpsu25-go

go 1.26
```

- [ ] **Step 2: Create `doc.go`**
```go
// Package serpsu25 is a Go client for the Serp.Su public API (V2): rank-tracking
// project management and reporting. It depends only on the Go standard library.
//
// Authenticate with a personal API key (sent as the X-ClientId header):
//
//	client := serpsu25.NewClient("YOUR-API-KEY")
//	projects, err := client.Projects.List(ctx, &serpsu25.ProjectListFilter{PageNo: 1, PageSize: 20})
package serpsu25
```

- [ ] **Step 3: Verify it builds**

Run: `cd /c/ACTUAL_PROJECTS/Go/serpsu25-go && go build ./...`
Expected: success (no files with code yet besides doc.go — builds clean).

- [ ] **Step 4: Init git + commit**
```bash
cd /c/ACTUAL_PROJECTS/Go/serpsu25-go
git init -q && printf '/serpsu25-go\n*.test\n' > .gitignore
git add . && git commit -q -m "chore: scaffold serpsu25-go module (Go 1.26, stdlib-only)"
```

---

## Task 1: Errors — `APIError` (`errors.go`)

**Files:** Create `errors.go`, `errors_test.go`

- [ ] **Step 1: Write the failing test** (`errors_test.go`)
```go
package serpsu25

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAPIError_ParsedFromGlobalErrorModel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(400)
		w.Write([]byte(`{"errorMessage":"bad","errorTracingId":"abc-1","invalidData":[{"error":"x"}]}`))
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	err := c.do(t.Context(), http.MethodGet, "/ping", nil, nil, nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("want *APIError, got %v", err)
	}
	if apiErr.StatusCode != 400 || apiErr.Message != "bad" || apiErr.TracingID != "abc-1" {
		t.Fatalf("unexpected: %+v", apiErr)
	}
	if len(apiErr.InvalidData) == 0 {
		t.Fatal("want raw invalidData")
	}
}
```

- [ ] **Step 2: Run — expect FAIL** (APIError/NewClient/do undefined)

Run: `go test ./... -run TestAPIError`  Expected: build/FAIL.

- [ ] **Step 3: Implement `errors.go`**
```go
package serpsu25

import (
	"encoding/json"
	"fmt"
)

// APIError is returned for any non-2xx API response, parsed from GlobalErrorModel.
type APIError struct {
	StatusCode  int             // HTTP status
	Message     string          // errorMessage
	TracingID   string          // errorTracingId
	InvalidData json.RawMessage // invalidData (validation details, may be nil)
}

func (e *APIError) Error() string {
	if e.TracingID != "" {
		return fmt.Sprintf("serpsu25: %d: %s (trace %s)", e.StatusCode, e.Message, e.TracingID)
	}
	return fmt.Sprintf("serpsu25: %d: %s", e.StatusCode, e.Message)
}

type globalErrorModel struct {
	ErrorMessage   string          `json:"errorMessage"`
	ErrorTracingID string          `json:"errorTracingId"`
	InvalidData    json.RawMessage `json:"invalidData"`
}

func parseAPIError(status int, body []byte) *APIError {
	e := &APIError{StatusCode: status}
	var g globalErrorModel
	if len(body) > 0 && json.Unmarshal(body, &g) == nil {
		e.Message = g.ErrorMessage
		e.TracingID = g.ErrorTracingID
		e.InvalidData = g.InvalidData
	}
	if e.Message == "" {
		e.Message = fmt.Sprintf("request failed with status %d", status)
	}
	return e
}
```
(Note: depends on `NewClient`/`do` from Task 2 — implement Task 2 next, then re-run this test in Task 2 Step 4.)

- [ ] **Step 4: Commit** `git add errors.go errors_test.go && git commit -q -m "feat: APIError + GlobalErrorModel parsing"`

---

## Task 2: Client core (`client.go`)

**Files:** Create `client.go`, `client_test.go`

- [ ] **Step 1: Write the failing test** (`client_test.go`)
```go
package serpsu25

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClient_Do_SetsAuthAndDecodes(t *testing.T) {
	var gotKey, gotPath, gotPublic string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotKey = r.Header.Get("X-ClientId")
		gotPath = r.URL.Path
		gotPublic = r.Header.Get("X-Public-Mode")
		io.WriteString(w, `{"name":"ok"}`)
	}))
	defer srv.Close()

	c := NewClient("secret", WithBaseURL(srv.URL), WithPublicMode())
	var out struct{ Name string `json:"name"` }
	if err := c.do(t.Context(), http.MethodGet, "/projects/x", nil, nil, &out); err != nil {
		t.Fatal(err)
	}
	if gotKey != "secret" || gotPath != "/api/v2/projects/x" || gotPublic != "true" || out.Name != "ok" {
		t.Fatalf("key=%q path=%q public=%q name=%q", gotKey, gotPath, gotPublic, out.Name)
	}
}

func TestClient_Do_204NoBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()
	c := NewClient("k", WithBaseURL(srv.URL))
	if err := c.do(t.Context(), http.MethodDelete, "/x", nil, nil, nil); err != nil {
		t.Fatal(err)
	}
}
```

- [ ] **Step 2: Run — expect FAIL.** Run: `go test ./... -run TestClient`  Expected: FAIL (undefined).

- [ ] **Step 3: Implement `client.go`**
```go
package serpsu25

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	defaultBaseURL   = "https://serp.su"
	apiPrefix        = "/api/v2"
	defaultUserAgent = "serpsu25-go"
)

// Client is the Serp.Su V2 API client. Create it with NewClient.
type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
	userAgent  string
	publicMode bool

	Folders    *FoldersService
	Projects   *ProjectsService
	Meta       *MetaService
	Phrases    *PhrasesService
	Import     *PhrasesImportService
	Frequency  *FrequencyService
	Report     *ReportService
	Charts     *ChartsService
	Snapshots  *SnapshotsService
	Export     *ExportService
	Sessions   *SessionsService
	Members    *MembersService
	Transfer   *TransferService
	ShareLinks *ShareLinksService
	Regions    *RegionsService
	Users      *UsersService
}

// Option configures a Client.
type Option func(*Client)

// WithBaseURL overrides the API host (e.g. a local stand). The /api/v2 prefix is added automatically.
func WithBaseURL(u string) Option { return func(c *Client) { c.baseURL = strings.TrimRight(u, "/") } }

// WithHTTPClient sets a custom *http.Client (timeouts, proxy, transport).
func WithHTTPClient(h *http.Client) Option { return func(c *Client) { c.httpClient = h } }

// WithUserAgent sets the User-Agent header.
func WithUserAgent(ua string) Option { return func(c *Client) { c.userAgent = ua } }

// WithPublicMode sends X-Public-Mode: true, enabling anonymous read access to public-project report endpoints.
func WithPublicMode() Option { return func(c *Client) { c.publicMode = true } }

// NewClient creates a client authenticated with the given API key (sent as X-ClientId).
func NewClient(apiKey string, opts ...Option) *Client {
	c := &Client{
		baseURL:    defaultBaseURL,
		apiKey:     apiKey,
		httpClient: &http.Client{Timeout: 30 * time.Second},
		userAgent:  defaultUserAgent,
	}
	for _, o := range opts {
		o(c)
	}
	c.Folders = &FoldersService{c}
	c.Projects = &ProjectsService{c}
	c.Meta = &MetaService{c}
	c.Phrases = &PhrasesService{c}
	c.Import = &PhrasesImportService{c}
	c.Frequency = &FrequencyService{c}
	c.Report = &ReportService{c}
	c.Charts = &ChartsService{c}
	c.Snapshots = &SnapshotsService{c}
	c.Export = &ExportService{c}
	c.Sessions = &SessionsService{c}
	c.Members = &MembersService{c}
	c.Transfer = &TransferService{c}
	c.ShareLinks = &ShareLinksService{c}
	c.Regions = &RegionsService{c}
	c.Users = &UsersService{c}
	return c
}

func (c *Client) newRequest(ctx context.Context, method, path string, query url.Values, body io.Reader) (*http.Request, error) {
	u := c.baseURL + apiPrefix + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, method, u, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-ClientId", c.apiKey)
	if c.publicMode {
		req.Header.Set("X-Public-Mode", "true")
	}
	if c.userAgent != "" {
		req.Header.Set("User-Agent", c.userAgent)
	}
	req.Header.Set("Accept", "application/json")
	return req, nil
}

// do sends a JSON request. body (marshalled to JSON) and out (decoded from JSON) may be nil.
func (c *Client) do(ctx context.Context, method, path string, query url.Values, body, out any) error {
	var r io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		r = bytes.NewReader(b)
	}
	req, err := c.newRequest(ctx, method, path, query, r)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return c.send(req, out)
}

// doMultipart uploads a single .xlsx file under form field "file".
func (c *Client) doMultipart(ctx context.Context, path string, query url.Values, fileName string, file io.Reader, out any) error {
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, err := mw.CreateFormFile("file", fileName)
	if err != nil {
		return err
	}
	if _, err := io.Copy(fw, file); err != nil {
		return err
	}
	if err := mw.Close(); err != nil {
		return err
	}
	req, err := c.newRequest(ctx, http.MethodPost, path, query, &buf)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	return c.send(req, out)
}

// doString sends a request whose 2xx body is a raw (non-JSON-object) string, returning it verbatim
// (a JSON-quoted string is unquoted). Used for endpoints like PATCH /Users/me/api-key.
func (c *Client) doString(ctx context.Context, method, path string, query url.Values, body any) (string, error) {
	var r io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return "", err
		}
		r = bytes.NewReader(b)
	}
	req, err := c.newRequest(ctx, method, path, query, r)
	if err != nil {
		return "", err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", parseAPIError(resp.StatusCode, raw)
	}
	s := strings.TrimSpace(string(raw))
	var quoted string
	if json.Unmarshal(raw, &quoted) == nil {
		return quoted, nil
	}
	return s, nil
}

func (c *Client) send(req *http.Request, out any) error {
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return parseAPIError(resp.StatusCode, raw)
	}
	if out == nil || resp.StatusCode == http.StatusNoContent || len(bytes_trim(raw)) == 0 {
		return nil
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("serpsu25: decode response: %w", err)
	}
	return nil
}

func bytes_trim(b []byte) []byte { return bytes.TrimSpace(b) }
```

- [ ] **Step 4: Run core + errors tests — expect PASS**

Run: `go test ./... -run 'TestClient|TestAPIError'`  Expected: PASS.

- [ ] **Step 5: Commit** `git add client.go client_test.go errors.go errors_test.go && git commit -q -m "feat: client core (do/doMultipart/doString) + service wiring stubs"`

> NOTE: Task 2 references service struct types (`FoldersService{}` …) not yet defined. To compile incrementally, add a temporary `services_stub.go` declaring `type FoldersService struct{ c *Client }` (and the other 15) — each real service task replaces/owns its type. Create that stub here and delete each line as its service task defines the real struct, OR define all 16 empty structs in client.go now and let service tasks attach methods. **Chosen approach:** declare all 16 `type XxxService struct{ client *Client }` in `client.go` (bottom), service tasks only add methods + DTOs. Update the NewClient wiring to `&FoldersService{client: c}` accordingly.

---

## Task 3: Enums (`enums.go`)

**Files:** Create `enums.go`, `enums_test.go`

Define typed `int`-based enums with exported constants, exactly per `docs/api/v2-api-reference.md` "Справочник перечислений" and `SerpSu25Shared/Enums/*.cs`. Int-on-wire enums need no custom marshalling. String-on-wire enums (`ResumeMode`, `QuickFilter`; `EndpointType` used as dictionary key) get a `String()` + `MarshalJSON`/`UnmarshalJSON`.

- [ ] **Step 1: Write `enums.go`** — int enums:
```go
package serpsu25

type JobStatus int
const (
	JobStatusPaused             JobStatus = 0
	JobStatusRunning            JobStatus = 1
	JobStatusFailed             JobStatus = 2
	JobStatusWaitingForApproval JobStatus = 3 // legacy
	JobStatusQueued             JobStatus = 4
)

type SessionStatus int
const (
	SessionStatusWaitingForApproval SessionStatus = 0
	SessionStatusPending            SessionStatus = 1
	SessionStatusAccepted           SessionStatus = 2
	SessionStatusRunning            SessionStatus = 3
	SessionStatusCompleted          SessionStatus = 4
	SessionStatusPaused             SessionStatus = 5
	SessionStatusFailed             SessionStatus = 6
	SessionStatusRejected           SessionStatus = 7
	SessionStatusQueued             SessionStatus = 8
)

type SearchSystem int
const ( SearchSystemYandex SearchSystem = 0; SearchSystemGoogle SearchSystem = 1 )

type Device int
const ( DeviceAll Device = 0; DeviceDesktop Device = 1; DevicePhone Device = 2; DeviceTablet Device = 3 )

type Top int
const ( TopTop10 Top = 0; TopTop50 Top = 1; TopTop100 Top = 2 ) // NOTE: index enum; some payloads use raw 10/50/100 — see inventory note per field

type SearchDomainType int
const ( SearchDomainRu SearchDomainType = 0; SearchDomainBy SearchDomainType = 1; SearchDomainKz SearchDomainType = 2; SearchDomainCom SearchDomainType = 3 )

type Language int
const (
	LanguageNone Language = 0; LanguageRussian Language = 1; LanguageUkrainian Language = 2
	LanguageBelarusian Language = 3; LanguageKazakh Language = 4; LanguageGerman Language = 5
	LanguageTurkish Language = 6; LanguageFrench Language = 7; LanguageEnglish Language = 8
)

type Syntax int
const (
	SyntaxNoQuotes Syntax = 0; SyntaxQuotes Syntax = 1; SyntaxQuotesExclamation Syntax = 2
	SyntaxBrackets Syntax = 3; SyntaxBracketsExclamation Syntax = 4; SyntaxBracketsQuotesExclamation Syntax = 5
)

type ProjectPermission int
const ( PermissionNone ProjectPermission = 0; PermissionView ProjectPermission = 1; PermissionEdit ProjectPermission = 2; PermissionCheckPositions ProjectPermission = 4; PermissionSharing ProjectPermission = 8 )

type TransferStatus int
const ( TransferStatusPending TransferStatus = 0; TransferStatusCompleted TransferStatus = 1; TransferStatusCancelled TransferStatus = 2; TransferStatusExpired TransferStatus = 3 )

type PhraseStatus int
const ( PhraseStatusNew PhraseStatus = 0; PhraseStatusExists PhraseStatus = 1 ) // verify exact values vs Enums/PhraseStatus.cs
```

- [ ] **Step 2: Add string-serialized enums** (`ResumeMode`, `QuickFilter`) with `MarshalJSON`/`UnmarshalJSON` emitting/reading the enum name (`"Auto"`,`"Continue"`,`"Fresh"`; `"Top10In"`…). Pattern:
```go
type ResumeMode int
const ( ResumeAuto ResumeMode = 0; ResumeContinue ResumeMode = 1; ResumeFresh ResumeMode = 2 )
var resumeModeNames = map[ResumeMode]string{ResumeAuto: "Auto", ResumeContinue: "Continue", ResumeFresh: "Fresh"}
func (m ResumeMode) MarshalJSON() ([]byte, error) { return json.Marshal(resumeModeNames[m]) }
func (m *ResumeMode) UnmarshalJSON(b []byte) error {
	var s string; if err := json.Unmarshal(b, &s); err != nil { return err }
	for k, v := range resumeModeNames { if v == s { *m = k; return nil } }
	return fmt.Errorf("serpsu25: unknown ResumeMode %q", s)
}
```
Do the same for `QuickFilter` (values `Top10In,Top10Out,Top100In,Top100Out,PositionsUp,PositionsDown,StrongDown`). Add any other enums the inventory marks needed by DTO fields (`ImportChangeType`, `SkipReason`, `ChartPointType`, `SharingType`, `Step`, `Accuracy`, `DayOfWeek`, `LaunchSource`, `EndpointType`) — check `api-inventory.json` field types + `SerpSu25Shared/Enums/*.cs` for exact members; int-on-wire unless inventory says string.

- [ ] **Step 3: Write `enums_test.go`** — round-trip the string enums:
```go
func TestResumeMode_JSON(t *testing.T) {
	b, _ := json.Marshal(ResumeContinue)
	if string(b) != `"Continue"` { t.Fatalf("got %s", b) }
	var m ResumeMode
	if err := json.Unmarshal([]byte(`"Fresh"`), &m); err != nil || m != ResumeFresh { t.Fatalf("m=%d err=%v", m, err) }
}
```
- [ ] **Step 4: Run** `go test ./... -run TestResumeMode`  Expected: PASS.
- [ ] **Step 5: Commit** `git add enums.go enums_test.go && git commit -q -m "feat: typed enums (int + string-serialized)"`

---

## Task 4: Shared models (`models.go`)

**Files:** Create `models.go`, `models_test.go`

- [ ] **Step 1: Implement** the cross-area shared types:
```go
package serpsu25

// PagedResult is the standard paged list envelope.
type PagedResult[T any] struct {
	Items      []T `json:"items"`
	TotalCount int `json:"totalCount"`
	PageNo     int `json:"pageNo"`
	PageSize   int `json:"pageSize"`
}

// FileURLResponse is returned by export/download endpoints: a temporary pre-signed URL (~15 min).
type FileURLResponse struct {
	URL string `json:"url"`
}
```
Plus any DTO that `api-inventory.json` shows used in ≥2 areas — most importantly the search-parameter view (`ReportParameterView` / `SearchReportParameter`) and `PhraseResponse`/`HistoryItem` if shared. Define each here exactly per inventory using the mapping table. (Scan inventory for DTO names appearing under multiple areas; put those here.)

- [ ] **Step 2: Test** — decode a `PagedResult[struct]` from JSON; assert fields. **Step 3: Run** `go test ./... -run TestPaged`. **Step 4: Commit** `git add models.go models_test.go && git commit -q -m "feat: shared models (PagedResult, FileURLResponse, shared entities)"`

---

## Tasks 5–20: Services (one task per area)

Each service task follows the **same recipe**. Implement them in dependency order so later integration is natural: **Folders → Users → Regions → Projects → Meta → Phrases → PhrasesImport → Frequency → Sessions → Snapshots → Report → Charts → Export → Members → ShareLinks → Transfer**.

**Recipe (apply to every service task):**

1. **Define DTOs** — open `docs/api-inventory.json`, find the area object (`.area == "<Area>"`). For every entry in its `dtos[]` that is request/response/nested for this area (and not already in `models.go`), write the Go struct in `<area>.go` using the **C#→Go mapping table** and `jsonName` for tags. Request structs: pointers+`,omitempty` for nullable/optional fields.
2. **Define the service + methods** — `type XxxService struct{ client *Client }` already declared in `client.go`; add one method per endpoint with the exact signature from the endpoint list below. Method bodies build the path (substituting path params via `fmt.Sprintf`), build `url.Values` for query params, and call `s.client.do/doMultipart/doString`. PagedResult responses → `*PagedResult[T]`. 204 → return only `error`. `FileUrlResponse` → `*FileURLResponse`. Raw-string responses → `doString`.
3. **TDD test** (`<area>_test.go`) — for EACH endpoint, a sub-test with an `httptest.Server` that asserts (a) `r.Method`, (b) `r.URL.Path` (full `/api/v2/...`), (c) for body endpoints the decoded request JSON matches, (d) query params present; then returns a canned JSON response and the test asserts the decoded Go result. Use the pattern below.
4. **Run** `go test ./... -run TestXxx` → PASS. **Commit** `git add <area>.go <area>_test.go && git commit -q -m "feat: <Area> service (<n> endpoints)"`.

**Canonical method + test pattern (example: Folders.Create):**
```go
// folders.go
type FoldersService struct{ client *Client }

type CreateFolderRequest struct {
	Name string `json:"name"`
}
type CreateFolderResult struct {
	FolderID string `json:"folderId"`
}

func (s *FoldersService) Create(ctx context.Context, req CreateFolderRequest) (*CreateFolderResult, error) {
	var out CreateFolderResult
	if err := s.client.do(ctx, http.MethodPost, "/Folders", nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
```
```go
// folders_test.go
func TestFolders_Create(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v2/Folders" { t.Fatalf("%s %s", r.Method, r.URL.Path) }
		var body CreateFolderRequest
		json.NewDecoder(r.Body).Decode(&body)
		if body.Name != "SEO" { t.Fatalf("name=%q", body.Name) }
		w.WriteHeader(201); io.WriteString(w, `{"folderId":"f-1"}`)
	}))
	defer srv.Close()
	c := NewClient("k", WithBaseURL(srv.URL))
	res, err := c.Folders.Create(t.Context(), CreateFolderRequest{Name: "SEO"})
	if err != nil || res.FolderID != "f-1" { t.Fatalf("res=%+v err=%v", res, err) }
}
```

### Exact endpoint signatures per service (verb · path · Go method · request → response)

> Path is the part AFTER `/api/v2`. Substitute `{projectId}` etc. with `fmt.Sprintf`. `PagedResult<T>` → `*PagedResult[T]`. Structs/fields per `api-inventory.json`.

**Task 5 — Folders** (`folders.go`, base `/Folders`):
- `GET /Folders` → `List(ctx) ([]FolderShort, error)` *(array, not paged)*
- `POST /Folders` → `Create(ctx, CreateFolderRequest) (*CreateFolderResult, error)`
- `PUT /Folders/{folderId}` → `Rename(ctx, folderID string, req RenameFolderRequest) error`
- `DELETE /Folders/{folderId}` → `Delete(ctx, folderID string) error`
- `PATCH /Folders/move` → `MoveProjects(ctx, MoveProjectsRequest) error`

**Task 6 — Users** (`users.go`, base `/Users`):
- `GET /Users/info` → `Info(ctx) (*UserResponse, error)`
- `GET /Users/email/{email}` → `ByEmail(ctx, email string) (*UserResponse, error)` (URL-escape email)
- `POST /Users/invite` → `Invite(ctx, InviteRequest) error`
- `GET /Users/me` → `Me(ctx) (*MeResponse, error)`
- `PATCH /Users/me/password` → `ChangePassword(ctx, ChangePasswordRequest) error`
- `PATCH /Users/me/api-key` → `RegenerateAPIKey(ctx) (string, error)` *(raw string → doString)*

**Task 7 — Regions** (`regions.go`, base `/regions`):
- `GET /regions` → `Search(ctx, opts ...) ([]ExternalRegion, error)` *(query params per inventory: search + searchSystem)*
- `POST /regions/list` → `ByIDs(ctx, GetRegionsRequest) ([]RegionResponse, error)`
- `POST /regions/sync` → `Sync(ctx, SyncRegionRequest) (*SyncRegionResult, error)` *(response `{id}`)*

**Task 8 — Projects** (`projects.go`, base `/Projects`):
- `GET /Projects` → `List(ctx, *ProjectListFilter) (*PagedResult[ProjectShortResponse], error)` *(filter → query params)*
- `POST /Projects` → `Create(ctx, CreateProjectRequest) (*ProjectDetailResponse, error)`
- `GET /Projects/{projectId}` → `Get(ctx, projectID string) (*ProjectDetailResponse, error)` *(supports public mode)*
- `PUT /Projects/{projectId}` → `Update(ctx, projectID string, req UpdateProjectRequest) (*ProjectDetailResponse, error)`
- `DELETE /Projects` → `Delete(ctx, DeleteProjectsRequest) error`
- `POST /Projects/validate-step` → `ValidateStep(ctx, ValidateStepRequest) error`

**Task 9 — Meta** (`meta.go`, base `/projects/{projectId}`):
- `GET …/meta` → `Get(ctx, projectID string) (*ProjectReportMetaResponse, error)`
- `GET …/dictionary` → `Dictionary(ctx, projectID string) (*ProjectReportDictionaryResponse, error)`
- `GET …/job-status` → `JobStatus(ctx, projectID string) (*JobStatusResponse, error)`
- `PUT …/settings/{type}` → `SaveSettings(ctx, projectID, settingsType string, req SettingsRequest) error` *(type ∈ compare|history|export; body polymorphic — model per inventory)*
- `PUT …/active-parameter` → `SaveActiveParameter(ctx, projectID string, req UpdateActiveParamRequest) error`
- `POST …/scheduler/toggle` → `ToggleScheduler(ctx, projectID string, req ToggleSchedulerRequest) (bool, error)` *(response `{enabled}`; return the bool)*

**Task 10 — Phrases** (`phrases.go`, base `/projects/{projectId}/phrases`):
- `GET …/{phraseId}/relevant-history` → `RelevantHistory(ctx, projectID string, phraseID int, searchParameterID string) (*PhraseHistoryReportResponse, error)` *(searchParameterId is query, required)*
- `GET …/export` → `Export(ctx, projectID string) (*FileURLResponse, error)`
- `DELETE …` → `Delete(ctx, projectID string, req RemovePhrasesRequest) error`
- `PUT …/{phraseId}` → `Update(ctx, projectID string, phraseID int, req UpdatePhraseRequest) error`

**Task 11 — PhrasesImport** (`import.go`, base `/projects/{projectId}/phrases/import`) — 13 endpoints:
- `GET …/active` → `Active(ctx, projectID string) (*ActiveImportResponse, error)`
- `POST …/upload/file` → `UploadFile(ctx, projectID, fileName string, r io.Reader) (*PhraseImportSummaryResponse, error)` *(multipart)*
- `POST …/upload/excel` → `UploadExcel(ctx, projectID, fileName string, r io.Reader) (*PhraseImportSummaryResponse, error)` *(multipart)*
- `POST …/upload/topvisor` → `UploadTopvisor(ctx, projectID, fileName string, r io.Reader) error` *(multipart, 204)*
- `POST …/diff` → `Diff(ctx, projectID string, req ImportDiffRequest) (*PagedResult[PhraseImportDiffResponse], error)`
- `POST …/apply` → `Apply(ctx, projectID string, req ImportFileRequest) (string, error)` *(raw → doString)*
- `POST …/append` → `Append(ctx, projectID string, req AddPhrasesRequest) (*AppendPhrasesResponse, error)`
- `POST …/promote-to-manual` → `PromoteToManual(ctx, projectID string, req ImportFileRequest) error`
- `POST …` → `AddManual(ctx, projectID string, req AddPhrasesRequest) error`
- `GET …/uploaded-lines` → `UploadedLines(ctx, projectID string) (*UploadedLinesResponse, error)` *(model the anonymous `{phrases, filteredCount}` as a named struct)*
- `DELETE …` → `Cancel(ctx, projectID string, req CancelImportRequest) error`
- `PUT …/uploaded-lines` → `UpdateUploadedLine(ctx, projectID string, line UploadedLine) error`
- `DELETE …/uploaded-lines` → `DeleteUploadedLines(ctx, projectID string, ids []int) error` *(body = raw int array)*

**Task 12 — Frequency** (`frequency.go`, base `/projects/{projectId}/phrases/frequency`):
- `POST …/preview` → `Preview(ctx, projectID, fileName string, r io.Reader) (*FrequencyImportPreviewResponse, error)` *(multipart)*
- `POST …/upload` → `Upload(ctx, projectID, fileName string, r io.Reader, regionID string) (*FrequencyImportApplyResponse, error)` *(multipart + regionId query)*

**Task 13 — Sessions** (`sessions.go`, base `/projects/session`):
- `GET …/endpoints/status` → `EndpointsStatus(ctx) (*ParserEndpointsOptions, error)`
- `POST …/start` → `Start(ctx, StartProjectsRequest) (*ProjectStartResult, error)`
- `POST …/pause` → `Pause(ctx, PauseProjectRequest) (*ProjectPauseResult, error)`
- `POST …/cancel` → `Cancel(ctx, PauseProjectRequest) (*ProjectPauseResult, error)`
- `POST …/resume` → `Resume(ctx, ResumeProjectsRequest) (*ResumeProjectResult, error)`

**Task 14 — Snapshots** (`snapshots.go`, base `/projects/{projectId}/snapshots`):
- `GET …` → `Timeline(ctx, projectID, parameterID string) ([]SnapshotTimelineResponse, error)` *(parameterId query)*
- `GET …/{snapshotId}/details` → `Details(ctx, projectID string, snapshotID int) (*SnapshotDetailsResponse, error)`
- `GET …/{snapshotId}/available-frequencies` → `AvailableFrequencies(ctx, projectID string, snapshotID int) ([]Syntax, error)` *(int[] → []Syntax)*

**Task 15 — Report** (`report.go`, base `/projects/{projectId}/report`):
- `POST …/rows/web` → `WebRows(ctx, projectID string, req PhraseFilterRequest) (*PagedResult[PhraseViewRow], error)`
- `POST …/rows/compare` → `CompareRows(ctx, projectID string, req GetSnapshotRowsRequest) (*PagedResult[SnapshotReportRowView], error)`
- `POST …/rows/history` → `HistoryRows(ctx, projectID string, req GetHistoryRowsRequest) (*PagedResult[HistoryReportRowView], error)`

**Task 16 — Charts** (`charts.go`, base `/projects/{projectId}/charts`):
- `GET …/circle` → `Circle(ctx, projectID string, subCheckID int, paramID string) (*CircleChartResponse, error)` *(query: subCheckId, paramId per inventory)*
- `GET …/top-percent` → `TopPercent(ctx, projectID string, p ChartQuery) (*TopBucketsChartResponse, error)`
- `GET …/top-abs` → `TopAbs(ctx, projectID string, p ChartQuery) (*TopBucketsChartResponse, error)`
- `GET …/visibility` → `Visibility(ctx, projectID string, p ChartQuery) (*SeriesChartResponse, error)`
- `GET …/avg-positions` → `AvgPositions(ctx, projectID string, p ChartQuery) (*SeriesChartResponse, error)`
  *(define `ChartQuery{ParamID string; DateFrom, DateTo *time.Time}` → query params per inventory)*

**Task 17 — Export** (`export.go`, base `/projects`):
- `POST /projects/{projectId}/export/compare` → `Compare(ctx, projectID string, req ExportCompareRequest) (*FileURLResponse, error)`
- `POST /projects/{projectId}/export/history` → `History(ctx, projectID string, req ExportHistoryRequest) (*FileURLResponse, error)`
- `POST /projects/export/compare/batch` → `CompareBatch(ctx, BatchExportCompareRequest) (*FileURLResponse, error)`
- `POST /projects/export/history/batch` → `HistoryBatch(ctx, BatchExportHistoryRequest) (*FileURLResponse, error)`

**Task 18 — Members** (`members.go`, base `/projects/{projectId}/members`):
- `GET …` → `List(ctx, projectID string) (*ProjectMembersResponse, error)`
- `POST …` → `Add(ctx, projectID string, req AddMemberRequest) error`
- `PUT …/{userId}` → `Update(ctx, projectID, userID string, req UpdateMemberRequest) error`
- `DELETE …/{userId}` → `Remove(ctx, projectID, userID string) error`

**Task 19 — ShareLinks** (`sharelinks.go`, base `/projects/{projectId}/share/link`):
- `GET …` → `Get(ctx, projectID string) (*ShareLinkResponse, error)`
- `POST …` → `Enable(ctx, projectID string) (*ShareLinkResponse, error)`
- `DELETE …` → `Disable(ctx, projectID string) error`

**Task 20 — Transfer** (`transfer.go`, base `/projects/{projectId}/transfer`):
- `POST …` → `Initiate(ctx, projectID string, req TransferRequest) error`
- `GET …/status` → `Status(ctx, projectID, token string) (*TransferStatusDto, error)` *(token query)*
- `POST …/confirm` → `Confirm(ctx, projectID string, req ConfirmTransferRequest) error`
- `POST …/cancel` → `Cancel(ctx, projectID string) error`
- `GET …/active` → `Active(ctx, projectID string) (*TransferStatusDto, error)` *(200 with body OR 204 → return nil,nil on 204)*

---

## Task 21: Package docs, examples, coverage check

**Files:** Create `README.md`, `example_test.go`

- [ ] **Step 1: `README.md`** — install (`go get github.com/moab-org/serpsu25-go`), auth, a runnable example, error handling (`errors.As(&APIError{})`), public mode, base-URL override.
- [ ] **Step 2: `example_test.go`** — `func ExampleClient_Projects_list()` style compilable examples for the 3–4 most common flows.
- [ ] **Step 3: Coverage check** — verify every inventory endpoint has a method:
```bash
go test ./... && go vet ./...
```
Then manually cross off all 77 endpoints in `api-inventory.json` against implemented methods (one method per endpoint). Confirm count = 77.
- [ ] **Step 4: Commit** `git add README.md example_test.go && git commit -q -m "docs: README + examples; full V2 coverage (77 endpoints)"`

---

## Self-Review

- **Spec coverage:** every section of `design.md` maps to a task — core (Tasks 1–4), 16 services (Tasks 5–20), docs/examples (Task 21). All 16 areas + 77 endpoints from `api-inventory.json` are enumerated in Tasks 5–20.
- **Placeholders:** field-level struct details are deferred to `api-inventory.json` (exhaustive, exact) + the deterministic mapping table — this is a precise reference, not a vague placeholder. Each service task lists exact endpoint signatures.
- **Type consistency:** service struct field is `client *Client` everywhere; `do/doMultipart/doString` signatures fixed in Task 2; `PagedResult[T]`/`FileURLResponse`/`APIError` defined once.
- **Open verification during impl:** exact enum member values for the less-common enums (`ImportChangeType`, `SkipReason`, `ChartPointType`, `SharingType`, `Step`, `Accuracy`, `DayOfWeek`, `EndpointType`, `PhraseStatus`) — confirm against `SerpSu25Shared/Enums/*.cs` when first referenced. Polymorphic `settings/{type}` body and any anonymous-object responses — model as named structs per `api-inventory.json` notes.
