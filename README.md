# serpsu25-go

A Go client for the [Serp.Su](https://serp.su) public API (V2): rank-tracking
project management and reporting.

- **Standard library only** — zero external dependencies.
- Covers all 16 public API areas (**77 endpoints**) via 16 thin service groups
  hanging off a single `Client`.
- Every call takes a `context.Context`, returns typed structs, and reports
  failures as a typed `*APIError`.

## Install

```sh
go get github.com/moab-org/serpsu25-go
```

Requires Go 1.26 or newer.

```go
import serpsu25 "github.com/moab-org/serpsu25-go"
```

## Authentication

The API authenticates with a **personal API key**, sent as the `X-ClientId`
header. Find or regenerate yours in the Serp.Su UI, or via
`client.Users.Me(ctx)` / `client.Users.RegenerateAPIKey(ctx)`.

```go
client := serpsu25.NewClient("YOUR-API-KEY")
```

Keep the key secret — treat it like a password.

## Quick start

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	serpsu25 "github.com/moab-org/serpsu25-go"
)

func main() {
	client := serpsu25.NewClient(os.Getenv("SERPSU_API_KEY"))
	ctx := context.Background()

	page, err := client.Projects.List(ctx, &serpsu25.ProjectListFilter{
		PageNumber: 1,
		PageSize:   20,
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("found %d projects (showing %d)\n", page.TotalCount, len(page.Items))
	for _, p := range page.Items {
		fmt.Printf("- %-40s %s\n", p.Name, p.URL)
	}
}
```

## Services

The `Client` exposes one service per API area:

| Service | Area |
|---|---|
| `client.Folders` | folders (group projects) |
| `client.Projects` | projects: list / create / get / update / delete |
| `client.Meta` | project meta, dictionary, job status, settings, scheduler |
| `client.Phrases` | phrases: relevant-url history, export, delete, update |
| `client.Import` | phrase import (upload / diff / apply / append / manual) |
| `client.Frequency` | frequency import (preview / upload) |
| `client.Report` | report rows: web / compare / history |
| `client.Charts` | charts: circle / top-percent / top-abs / visibility / avg-positions |
| `client.Snapshots` | snapshots: timeline / details / available frequencies |
| `client.Export` | XLSX export: compare / history (single + batch) |
| `client.Sessions` | position-check sessions: start / pause / cancel / resume |
| `client.Members` | project members: list / add / update / remove |
| `client.Transfer` | project ownership transfer |
| `client.ShareLinks` | public share links: get / enable / disable |
| `client.Regions` | regions: search / by ids / sync |
| `client.Users` | current user, invite, password, API key |

Every method follows the same shape, e.g.:

```go
detail, err := client.Projects.Get(ctx, projectID)
folders, err := client.Folders.List(ctx)
err = client.Folders.Delete(ctx, folderID)
```

## Error handling

Any non-2xx response is returned as a typed `*APIError` carrying the HTTP
status, the server-side message, a tracing id, and the raw validation payload.
Use `errors.As` to inspect it:

```go
import "errors"

_, err := client.Projects.Get(ctx, projectID)
if err != nil {
	var apiErr *serpsu25.APIError
	if errors.As(err, &apiErr) {
		switch apiErr.StatusCode {
		case 404:
			// not found
		case 401, 403:
			// bad / missing API key, or no access
		default:
			log.Printf("API error %d: %s (trace %s)",
				apiErr.StatusCode, apiErr.Message, apiErr.TracingID)
		}
		// apiErr.InvalidData holds the raw per-field validation JSON, if any.
	} else {
		// transport / context error (timeout, DNS, cancellation, ...)
		log.Fatal(err)
	}
}
```

`APIError` fields:

- `StatusCode int` — HTTP status code.
- `Message string` — `errorMessage` from the server.
- `TracingID string` — `errorTracingId`, useful for support.
- `InvalidData json.RawMessage` — raw `invalidData` validation details (may be nil).

## Public mode (anonymous read access)

Public projects expose their report endpoints anonymously. Enable public mode to
read them without an API key:

```go
client := serpsu25.NewClient("", serpsu25.WithPublicMode())

rows, err := client.Report.WebRows(ctx, publicProjectID, serpsu25.PhraseFilterRequest{
	PageNumber:    1,
	PageSize:      100,
	AddPagination: true,
	SortField:     "Phrase",
	IsAsc:         true,
})
```

This sends `X-Public-Mode: true` and grants read-only access to public-project
report endpoints (`Projects.Get`, `Report.*`, etc.). It does **not** grant write
access or access to private projects.

## Base URL override

By default requests go to `https://serp.su`. Point the client at another host
(e.g. a local stand or staging) with `WithBaseURL`. Pass only `scheme://host[:port]`
— the `/api/v2` prefix is added for you:

```go
client := serpsu25.NewClient(
	apiKey,
	serpsu25.WithBaseURL("http://localhost:5000"),
)
```

## Other options

```go
client := serpsu25.NewClient(
	apiKey,
	serpsu25.WithHTTPClient(&http.Client{Timeout: 60 * time.Second}), // custom transport / timeouts
	serpsu25.WithUserAgent("my-app/1.0"),                             // custom User-Agent
)
```

The default `*http.Client` has a 30s timeout; supply your own to change timeouts,
add a proxy, or instrument the transport. Per-call deadlines and cancellation work
through the `context.Context` you pass to every method.

## Pagination

List endpoints that paginate return a `PagedResult[T]`:

```go
type PagedResult[T any] struct {
	Items      []T `json:"items"`
	TotalCount int `json:"totalCount"`
}
```

`TotalCount` is the number of matching items before pagination; page through by
incrementing the request's `PageNumber`.

## Exports

Export and download endpoints return a `*FileURLResponse` with a short-lived,
pre-signed `URL` (~15 minutes). The client does not download the file for you —
fetch the URL yourself:

```go
file, err := client.Export.Compare(ctx, projectID, req)
if err != nil {
	log.Fatal(err)
}
resp, err := http.Get(file.URL)
// ... stream resp.Body to disk
```

## More examples

See [`example_test.go`](example_test.go) for runnable, godoc-rendered examples of
the common flows (listing projects, error handling, public mode, base-URL
override, folders, starting a check session, and exports).

## License

See the repository for license details.
