package serpsu25

import (
	"context"
	"fmt"
	"net/http"
)

// FolderShortResponse is a folder as listed by Folders.List. It carries only the
// folder id, name and owner. UserID may differ from the caller for folders that
// surface because they contain a project shared to the caller.
type FolderShortResponse struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	UserID string `json:"userId"`
}

// CreateFolderRequest is the body of Folders.Create. Name is required
// (non-empty), at most 64 characters, and must be unique among the user's
// visible folders.
type CreateFolderRequest struct {
	Name string `json:"name"`
}

// CreateFolderResult is returned (HTTP 201) by Folders.Create. Note the JSON key
// is "folderId", not "id".
type CreateFolderResult struct {
	FolderID string `json:"folderId"`
}

// RenameFolderRequest is the body of Folders.Rename. Name must be 2..60
// characters, contain only allowed characters, and be unique among the owner's
// visible folders.
type RenameFolderRequest struct {
	Name string `json:"name"`
}

// MoveProjectsToFolderRequest is the body of Folders.MoveProjects. ProjectIds
// must be non-empty; the move is all-or-nothing. TargetFolderID is nil to move
// the projects to the root (no folder); a non-nil value must reference an
// existing folder.
type MoveProjectsToFolderRequest struct {
	ProjectIds     []string `json:"projectIds"`
	TargetFolderID *string  `json:"targetFolderId,omitempty"`
}

// List returns the folders visible to the current user: their own visible
// folders plus other users' folders that contain a project shared to them.
func (s *FoldersService) List(ctx context.Context) ([]FolderShortResponse, error) {
	var out []FolderShortResponse
	if err := s.client.do(ctx, http.MethodGet, "/Folders", nil, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// Create creates a folder under the current user and returns its generated id.
func (s *FoldersService) Create(ctx context.Context, req CreateFolderRequest) (*CreateFolderResult, error) {
	var out CreateFolderResult
	if err := s.client.do(ctx, http.MethodPost, "/Folders", nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Rename renames the folder identified by folderID.
func (s *FoldersService) Rename(ctx context.Context, folderID string, req RenameFolderRequest) error {
	return s.client.do(ctx, http.MethodPut, fmt.Sprintf("/Folders/%s", folderID), nil, req, nil)
}

// Delete soft-deletes the folder identified by folderID. This also hides every
// one of the owner's projects inside that folder (they are not moved to root).
func (s *FoldersService) Delete(ctx context.Context, folderID string) error {
	return s.client.do(ctx, http.MethodDelete, fmt.Sprintf("/Folders/%s", folderID), nil, nil, nil)
}

// MoveProjects moves the given projects into the target folder, or to the root
// when TargetFolderID is nil. The operation is all-or-nothing.
func (s *FoldersService) MoveProjects(ctx context.Context, req MoveProjectsToFolderRequest) error {
	return s.client.do(ctx, http.MethodPatch, "/Folders/move", nil, req, nil)
}
