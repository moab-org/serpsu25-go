package serpsu25

import (
	"context"
	"fmt"
	"net/http"
)

// ShareLinkResponse describes the public share link ("shara") of a project's
// report: the short public URL and whether anonymous access is enabled.
//
// ShortURL is the projects.short_url value; it is empty while the project is not
// public or the link has never been generated. On Get it may be lazily filled,
// and after a successful Enable it is always non-empty. IsPublic reflects
// projects.is_public: when true the report is reachable anonymously through the
// short URL (and via the X-Public-Mode header on report-view endpoints).
type ShareLinkResponse struct {
	ShortURL string `json:"shortUrl"`
	IsPublic bool   `json:"isPublic"`
}

// Get returns the current share link state for the project. It is not purely
// read-only: if the project is already public but its short URL is empty, the
// server lazily generates and persists the short URL before returning it.
// Requires the Sharing permission; anonymous/public mode is not supported here.
func (s *ShareLinksService) Get(ctx context.Context, projectID string) (*ShareLinkResponse, error) {
	var out ShareLinkResponse
	if err := s.client.do(ctx, http.MethodGet, fmt.Sprintf("/projects/%s/share/link", projectID), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Enable turns on public access for the project (is_public=true) and ensures a
// short URL exists, generating one via the external short-link service if needed
// or reusing the existing one. It is idempotent and takes no request body; the
// returned response always has IsPublic=true and a non-empty ShortURL.
func (s *ShareLinksService) Enable(ctx context.Context, projectID string) (*ShareLinkResponse, error) {
	var out ShareLinkResponse
	if err := s.client.do(ctx, http.MethodPost, fmt.Sprintf("/projects/%s/share/link", projectID), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Disable turns off public access for the project (is_public=false) and clears
// the stored short URL. The upstream short link is not deleted, so re-enabling
// generates a new one. It is idempotent and returns 204 No Content.
func (s *ShareLinksService) Disable(ctx context.Context, projectID string) error {
	return s.client.do(ctx, http.MethodDelete, fmt.Sprintf("/projects/%s/share/link", projectID), nil, nil, nil)
}
