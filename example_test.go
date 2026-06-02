package serpsu25_test

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	serpsu25 "github.com/moab-org/serpsu25-go"
)

// Construct a client with a personal API key and list the first page of projects.
func ExampleNewClient() {
	client := serpsu25.NewClient(os.Getenv("SERPSU_API_KEY"))

	page, err := client.Projects.List(context.Background(), &serpsu25.ProjectListFilter{
		PageNumber: 1,
		PageSize:   20,
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("found %d projects (showing %d)\n", page.TotalCount, len(page.Items))
	for _, p := range page.Items {
		fmt.Printf("- %s (%s)\n", p.Name, p.URL)
	}
}

// Inspect a failed call as a typed *APIError using errors.As to read the HTTP
// status, the server-side message and the tracing id.
func ExampleAPIError() {
	client := serpsu25.NewClient("invalid-key")

	_, err := client.Projects.Get(context.Background(), "00000000-0000-0000-0000-000000000000")
	if err != nil {
		var apiErr *serpsu25.APIError
		if errors.As(err, &apiErr) {
			fmt.Printf("status=%d message=%q trace=%s\n", apiErr.StatusCode, apiErr.Message, apiErr.TracingID)
			if apiErr.StatusCode == 404 {
				fmt.Println("project not found")
			}
		} else {
			fmt.Println("transport error:", err)
		}
	}
}

// Read a public project's current-position report anonymously by enabling public
// mode. No write access is granted; only public-project report endpoints work.
func ExampleWithPublicMode() {
	client := serpsu25.NewClient("", serpsu25.WithPublicMode())

	const projectID = "11111111-1111-1111-1111-111111111111"
	rows, err := client.Report.WebRows(context.Background(), projectID, serpsu25.PhraseFilterRequest{
		PageNumber:    1,
		PageSize:      100,
		AddPagination: true,
		SortField:     "Phrase",
		IsAsc:         true,
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("%d phrases\n", rows.TotalCount)
}

// Point the client at a different host (for example a local stand). The /api/v2
// prefix is added automatically, so pass only scheme://host[:port].
func ExampleWithBaseURL() {
	client := serpsu25.NewClient(
		os.Getenv("SERPSU_API_KEY"),
		serpsu25.WithBaseURL("http://localhost:5000"),
	)

	me, err := client.Users.Me(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("logged in as", me.Email)
}

// Create a folder, then move two projects into it.
func ExampleFoldersService_Create() {
	client := serpsu25.NewClient(os.Getenv("SERPSU_API_KEY"))
	ctx := context.Background()

	folder, err := client.Folders.Create(ctx, serpsu25.CreateFolderRequest{Name: "SEO clients"})
	if err != nil {
		log.Fatal(err)
	}

	err = client.Folders.MoveProjects(ctx, serpsu25.MoveProjectsToFolderRequest{
		ProjectIds:     []string{"project-a", "project-b"},
		TargetFolderID: &folder.FolderID,
	})
	if err != nil {
		log.Fatal(err)
	}
}

// Start a position check for one project, then poll its job status.
func ExampleSessionsService_Start() {
	client := serpsu25.NewClient(os.Getenv("SERPSU_API_KEY"))
	ctx := context.Background()

	const projectID = "22222222-2222-2222-2222-222222222222"
	if _, err := client.Sessions.Start(ctx, serpsu25.StartProjectsRequest{
		Targets: []serpsu25.StartProjectsItemRequest{
			{ProjectID: projectID, ParameterIDs: []string{"param-1"}},
		},
	}); err != nil {
		log.Fatal(err)
	}

	for {
		status, err := client.Meta.JobStatus(ctx, projectID)
		if err != nil {
			log.Fatal(err)
		}
		if status.JobStatus != serpsu25.JobStatusRunning && status.JobStatus != serpsu25.JobStatusQueued {
			break
		}
		time.Sleep(10 * time.Second)
	}
	fmt.Println("check finished")
}

// Request a temporary download URL for a compare export, then fetch the file
// yourself (the URL is pre-signed and expires after a few minutes).
func ExampleExportService_Compare() {
	client := serpsu25.NewClient(os.Getenv("SERPSU_API_KEY"))

	const projectID = "33333333-3333-3333-3333-333333333333"
	file, err := client.Export.Compare(context.Background(), projectID, serpsu25.ExportCompareRequest{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("download from:", file.URL)
}
