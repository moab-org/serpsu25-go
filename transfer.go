package serpsu25

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

// TransferRequest is the body of Transfer.Initiate. Email is the address of an
// already-registered recipient user who will become the new project owner; the
// API returns 404 if no user is registered under that address.
type TransferRequest struct {
	Email string `json:"email"`
}

// ConfirmTransferRequest is the body of Transfer.Confirm. Token is the one-time
// transfer token delivered to the recipient in the invitation email.
type ConfirmTransferRequest struct {
	Token string `json:"token"`
}

// TransferStatusDto describes a pending or finished project ownership transfer,
// returned by Transfer.Status and Transfer.Active.
//
// Status carries the textual form of the transfer state and is one of
// "Pending", "Completed", "Cancelled" or "Expired" (the server serializes the
// enum name, not a number). For Status it may be computed as "Expired" on the
// fly when a pending request is past its expiry; for Active it is always
// "Pending". ExpiresAt is the UTC moment the request stops being valid and is
// nil when the transfer is no longer pending.
type TransferStatusDto struct {
	TargetEmail string     `json:"targetEmail"`
	Status      string     `json:"status"`
	ExpiresAt   *time.Time `json:"expiresAt"`
	ProjectName string     `json:"projectName"`
	OwnerEmail  string     `json:"ownerEmail"`
}

// Initiate starts transferring ownership of the project to the user registered
// under req.Email. It cancels any prior pending transfer for the project,
// issues a fresh token valid for 24 hours and sends the recipient an invitation
// email. Owner-only; the recipient must already be a registered user (else the
// API returns 404). Returns no body on success (204 No Content).
func (s *TransferService) Initiate(ctx context.Context, projectID string, req TransferRequest) error {
	return s.client.do(ctx, http.MethodPost, fmt.Sprintf("/projects/%s/transfer", projectID), nil, req, nil)
}

// Status returns the state of the transfer identified by projectID and token,
// the token taken from the recipient's invitation email. Only the recipient may
// read it (otherwise the API returns 403); an unknown projectID+token pair
// yields 404. A pending request past its expiry is reported with Status
// "Expired".
func (s *TransferService) Status(ctx context.Context, projectID, token string) (*TransferStatusDto, error) {
	q := url.Values{}
	q.Set("token", token)
	var out TransferStatusDto
	if err := s.client.do(ctx, http.MethodGet, fmt.Sprintf("/projects/%s/transfer/status", projectID), q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Confirm accepts a pending transfer, making the caller the new project owner.
// The caller must be the transfer recipient and the request must still be
// pending and unexpired; the whole ownership swap is applied atomically. Returns
// no body on success (204 No Content).
func (s *TransferService) Confirm(ctx context.Context, projectID string, req ConfirmTransferRequest) error {
	return s.client.do(ctx, http.MethodPost, fmt.Sprintf("/projects/%s/transfer/confirm", projectID), nil, req, nil)
}

// Cancel revokes any pending transfer for the project, invalidating the
// previously issued token. Owner-only and idempotent: it returns 204 No Content
// even when there is nothing to cancel.
func (s *TransferService) Cancel(ctx context.Context, projectID string) error {
	return s.client.do(ctx, http.MethodPost, fmt.Sprintf("/projects/%s/transfer/cancel", projectID), nil, nil, nil)
}

// Active returns the single pending, unexpired transfer for the project, or nil
// when there is none (the API answers 204 No Content in that case). Owner-only;
// the returned Status is always "Pending".
func (s *TransferService) Active(ctx context.Context, projectID string) (*TransferStatusDto, error) {
	var out TransferStatusDto
	if err := s.client.do(ctx, http.MethodGet, fmt.Sprintf("/projects/%s/transfer/active", projectID), nil, nil, &out); err != nil {
		return nil, err
	}
	if out.Status == "" {
		return nil, nil
	}
	return &out, nil
}
