package serpsu25

import (
	"context"
	"fmt"
	"net/http"
)

// ProjectMembersResponse is returned by Members.List: the project name plus the
// full member list (including the owner). It is read-only.
type ProjectMembersResponse struct {
	ProjectName string           `json:"projectName"`
	Members     []MemberResponse `json:"members"`
}

// MemberResponse is one project member. The owner row has IsOwner=true and always
// has full effective rights regardless of the individual permission flags. Email
// is a denormalized copy of the access record and may be stale if the user later
// changed their email.
type MemberResponse struct {
	UserID              string `json:"userId"`
	Email               string `json:"email"`
	IsOwner             bool   `json:"isOwner"`
	AllowView           bool   `json:"allowView"`
	AllowEdit           bool   `json:"allowEdit"`
	AllowCheckPositions bool   `json:"allowCheckPositions"`
	AllowSharing        bool   `json:"allowSharing"`
}

// AddMemberRequest is the body of Members.Add. UserID must reference an existing
// registered user. The server applies the forceView rule: any of AllowEdit,
// AllowCheckPositions or AllowSharing being true forces AllowView to true.
type AddMemberRequest struct {
	UserID              string `json:"userId"`
	AllowView           bool   `json:"allowView"`
	AllowEdit           bool   `json:"allowEdit"`
	AllowCheckPositions bool   `json:"allowCheckPositions"`
	AllowSharing        bool   `json:"allowSharing"`
}

// UpdateMemberRequest is the body of Members.Update. It fully overwrites the
// four permission flags of an existing member (it is not a partial patch): a
// flag left false overwrites the current value. The forceView rule applies. The
// target user is taken from the path, not the body.
type UpdateMemberRequest struct {
	AllowView           bool `json:"allowView"`
	AllowEdit           bool `json:"allowEdit"`
	AllowCheckPositions bool `json:"allowCheckPositions"`
	AllowSharing        bool `json:"allowSharing"`
}

// List returns the project name and the full member list (including the owner)
// for the given project. Requires the Sharing permission; anonymous/public mode
// is not supported.
func (s *MembersService) List(ctx context.Context, projectID string) (*ProjectMembersResponse, error) {
	var out ProjectMembersResponse
	if err := s.client.do(ctx, http.MethodGet, fmt.Sprintf("/projects/%s/members", projectID), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Add grants project access to an already-registered user. It is not idempotent:
// re-adding the same user fails. The project must not be collecting positions and
// must have fewer than 10 access rows (owner included).
func (s *MembersService) Add(ctx context.Context, projectID string, req AddMemberRequest) error {
	return s.client.do(ctx, http.MethodPost, fmt.Sprintf("/projects/%s/members", projectID), nil, req, nil)
}

// Update overwrites the permission flags of an existing member. The owner cannot
// be modified this way, and the project must not be collecting positions.
func (s *MembersService) Update(ctx context.Context, projectID, userID string, req UpdateMemberRequest) error {
	return s.client.do(ctx, http.MethodPut, fmt.Sprintf("/projects/%s/members/%s", projectID, userID), nil, req, nil)
}

// Remove revokes a member's access, deleting their access row. The owner cannot
// be removed (use the Transfer area), and the project must not be collecting
// positions.
func (s *MembersService) Remove(ctx context.Context, projectID, userID string) error {
	return s.client.do(ctx, http.MethodDelete, fmt.Sprintf("/projects/%s/members/%s", projectID, userID), nil, nil, nil)
}
