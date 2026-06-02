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
	c.Folders = &FoldersService{client: c}
	c.Projects = &ProjectsService{client: c}
	c.Meta = &MetaService{client: c}
	c.Phrases = &PhrasesService{client: c}
	c.Import = &PhrasesImportService{client: c}
	c.Frequency = &FrequencyService{client: c}
	c.Report = &ReportService{client: c}
	c.Charts = &ChartsService{client: c}
	c.Snapshots = &SnapshotsService{client: c}
	c.Export = &ExportService{client: c}
	c.Sessions = &SessionsService{client: c}
	c.Members = &MembersService{client: c}
	c.Transfer = &TransferService{client: c}
	c.ShareLinks = &ShareLinksService{client: c}
	c.Regions = &RegionsService{client: c}
	c.Users = &UsersService{client: c}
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
	if out == nil || resp.StatusCode == http.StatusNoContent || len(bytes.TrimSpace(raw)) == 0 {
		return nil
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("serpsu25: decode response: %w", err)
	}
	return nil
}

type (
	// FoldersService groups project folder operations.
	FoldersService struct{ client *Client }
	// ProjectsService groups rank-tracking project operations.
	ProjectsService struct{ client *Client }
	// MetaService groups project report header (meta) operations.
	MetaService struct{ client *Client }
	// PhrasesService groups project phrase operations.
	PhrasesService struct{ client *Client }
	// PhrasesImportService groups phrase import operations.
	PhrasesImportService struct{ client *Client }
	// FrequencyService groups Wordstat frequency import operations.
	FrequencyService struct{ client *Client }
	// ReportService groups report row (web/compare/history) operations.
	ReportService struct{ client *Client }
	// ChartsService groups project chart operations.
	ChartsService struct{ client *Client }
	// SnapshotsService groups project check snapshot operations.
	SnapshotsService struct{ client *Client }
	// ExportService groups report export operations.
	ExportService struct{ client *Client }
	// SessionsService groups project check session operations.
	SessionsService struct{ client *Client }
	// MembersService groups project member operations.
	MembersService struct{ client *Client }
	// TransferService groups project ownership transfer operations.
	TransferService struct{ client *Client }
	// ShareLinksService groups public share link operations.
	ShareLinksService struct{ client *Client }
	// RegionsService groups region lookup operations.
	RegionsService struct{ client *Client }
	// UsersService groups user account operations.
	UsersService struct{ client *Client }
)
