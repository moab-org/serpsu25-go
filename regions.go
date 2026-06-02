package serpsu25

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// ExternalRegion is one autocomplete suggestion returned by Regions.Search. It is
// proxied verbatim from an external region API and is NOT persisted: feed Name and
// Code into Regions.Sync to add the region to the local catalog. Code is the
// region's identifier within the queried search system.
type ExternalRegion struct {
	Name string `json:"name"`
	Code string `json:"code"`
}

// GetRegionsRequest is the body of Regions.ByIDs: the region ids to resolve to
// names against the local catalog. Ids must be non-empty (an empty list yields a
// 400). Unknown ids are silently dropped and the result order is not guaranteed
// to match the input order.
type GetRegionsRequest struct {
	Ids []string `json:"ids"`
}

// RegionResponse is a local-catalog region returned by Regions.ByIDs. It carries
// only the id and name; per-search-system codes are not exposed here.
type RegionResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// SyncRegionRequest is the body of Regions.Sync. Name is the upsert key and is
// matched exactly (no trimming, case-sensitive); Code and SearchSystem typically
// come from an ExternalRegion entry returned by Regions.Search.
type SyncRegionRequest struct {
	Name         string       `json:"name"`
	Code         string       `json:"code"`
	SearchSystem SearchSystem `json:"searchSystem"`
}

// SyncRegionResult is returned by Regions.Sync: the id of the existing-or-newly
// created region in the local catalog.
type SyncRegionResult struct {
	ID string `json:"id"`
}

// RegionSearchOption configures a Regions.Search call.
type RegionSearchOption func(*regionSearchParams)

type regionSearchParams struct {
	search          string
	hasSearch       bool
	searchSystem    SearchSystem
	hasSearchSystem bool
}

// WithRegionSearch sets the autocomplete query string. When omitted (or blank on
// the server) the API returns an empty list without calling the external service.
func WithRegionSearch(search string) RegionSearchOption {
	return func(p *regionSearchParams) {
		p.search = search
		p.hasSearch = true
	}
}

// WithRegionSearchSystem selects the search engine to query (Yandex or Google).
// When omitted the server defaults to Yandex (search system 0).
func WithRegionSearchSystem(system SearchSystem) RegionSearchOption {
	return func(p *regionSearchParams) {
		p.searchSystem = system
		p.hasSearchSystem = true
	}
}

// Search proxies the external region autocomplete API and returns matching
// regions. These results are not persisted; use Sync to add a region to the local
// catalog. With no options the server queries Yandex and, with a blank query,
// returns an empty list.
func (s *RegionsService) Search(ctx context.Context, opts ...RegionSearchOption) ([]ExternalRegion, error) {
	var p regionSearchParams
	for _, o := range opts {
		o(&p)
	}
	q := url.Values{}
	if p.hasSearch {
		q.Set("search", p.search)
	}
	if p.hasSearchSystem {
		q.Set("searchSystem", strconv.Itoa(int(p.searchSystem)))
	}
	var out []ExternalRegion
	if err := s.client.do(ctx, http.MethodGet, "/regions", q, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// ByIDs resolves the given region ids to their names from the local catalog.
// Unknown ids are silently omitted; the result order is defined by the database.
func (s *RegionsService) ByIDs(ctx context.Context, req GetRegionsRequest) ([]RegionResponse, error) {
	var out []RegionResponse
	if err := s.client.do(ctx, http.MethodPost, "/regions/list", nil, req, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// Sync upserts a region into the global local catalog by exact name, writing the
// code for the given search system, and returns the existing-or-new region id.
// Ownership is not checked. Name and Code typically come from a Search result.
func (s *RegionsService) Sync(ctx context.Context, req SyncRegionRequest) (*SyncRegionResult, error) {
	var out SyncRegionResult
	if err := s.client.do(ctx, http.MethodPost, "/regions/sync", nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
