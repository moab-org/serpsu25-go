package serpsu25

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

// UserResponse is returned by Users.Info and Users.ByEmail. Email is a pointer
// because Users.Info returns email = null when no matching record exists in the
// database (the id then still comes from the authentication claim).
type UserResponse struct {
	ID    string  `json:"id"`
	Email *string `json:"email"`
}

// InviteRequest is the body of Users.Invite. Email is the recipient address; it
// is not format-validated by the API and the invite is delivered asynchronously.
type InviteRequest struct {
	Email string `json:"email"`
}

// MeResponse is the full profile of the current user returned by Users.Me.
//
// APIKey is the personal secret used in the X-ClientId header: treat it as a
// secret and do not log or cache it in plaintext.
type MeResponse struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	IsAdmin   bool      `json:"isAdmin"`
	APIKey    string    `json:"apiKey"`
	CreatedAt time.Time `json:"createdAt"`
}

// ChangePasswordRequest is the body of Users.ChangePassword. NewPassword must
// satisfy the server policy: at least 8 characters with lower- and upper-case
// letters, a digit and a special (non-alphanumeric) character.
type ChangePasswordRequest struct {
	CurrentPassword string `json:"currentPassword"`
	NewPassword     string `json:"newPassword"`
}

// Info returns the id (from the authentication claim) and email of the current
// user. Unlike Me it does not fail when the user record is missing: the email is
// then nil.
func (s *UsersService) Info(ctx context.Context) (*UserResponse, error) {
	var out UserResponse
	if err := s.client.do(ctx, http.MethodGet, "/Users/info", nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ByEmail resolves an email address to a user record (case-insensitive). It
// returns an *APIError with StatusCode 404 if no user has that email.
func (s *UsersService) ByEmail(ctx context.Context, email string) (*UserResponse, error) {
	var out UserResponse
	path := fmt.Sprintf("/Users/email/%s", url.PathEscape(email))
	if err := s.client.do(ctx, http.MethodGet, path, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Invite queues an invitation email to the given address on behalf of the
// current user. A nil error means the message was accepted for asynchronous
// delivery, not that the email was delivered.
func (s *UsersService) Invite(ctx context.Context, req InviteRequest) error {
	return s.client.do(ctx, http.MethodPost, "/Users/invite", nil, req, nil)
}

// Me returns the current user's full profile, including the plaintext API key.
func (s *UsersService) Me(ctx context.Context) (*MeResponse, error) {
	var out MeResponse
	if err := s.client.do(ctx, http.MethodGet, "/Users/me", nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ChangePassword changes the current user's password. The API key is not
// affected and existing key-based sessions are not invalidated.
func (s *UsersService) ChangePassword(ctx context.Context, req ChangePasswordRequest) error {
	return s.client.do(ctx, http.MethodPatch, "/Users/me/password", nil, req, nil)
}

// RegenerateAPIKey issues a new personal API key, returning it as a raw string.
// The previous key stops working immediately; if the client authenticates via
// X-ClientId, replace the key used by NewClient with the returned value.
func (s *UsersService) RegenerateAPIKey(ctx context.Context) (string, error) {
	return s.client.doString(ctx, http.MethodPatch, "/Users/me/api-key", nil, nil)
}
