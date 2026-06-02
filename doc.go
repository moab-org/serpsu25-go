// Package serpsu25 is a Go client for the Serp.Su public API (V2): rank-tracking
// project management and reporting. It depends only on the Go standard library.
//
// Authenticate with a personal API key (sent as the X-ClientId header):
//
//	client := serpsu25.NewClient("YOUR-API-KEY")
//	projects, err := client.Projects.List(ctx, &serpsu25.ProjectListFilter{PageNumber: 1, PageSize: 20})
package serpsu25
