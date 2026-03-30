package lunogram

import (
	"context"
	"net/http"
)

// UpsertUserScheduled creates or updates a scheduled resource for a user.
// This triggers journey entrance recalculation for any journeys that depend
// on the scheduled resource.
func (c *Client) UpsertUserScheduled(ctx context.Context, req *UpsertUserScheduledRequest) (*ScheduledAccepted, error) {
	var accepted ScheduledAccepted
	if err := c.do(ctx, http.MethodPost, "/api/client/users/scheduled", req, &accepted); err != nil {
		return nil, err
	}
	return &accepted, nil
}

// DeleteUserScheduled deletes all scheduled instances for a user with
// the given resource name. This cancels any pending journey entrance states.
func (c *Client) DeleteUserScheduled(ctx context.Context, req *DeleteUserScheduledRequest) error {
	return c.do(ctx, http.MethodDelete, "/api/client/users/scheduled", req, nil)
}

// UpsertOrganizationScheduled creates or updates a scheduled resource for
// an organization. This triggers journey entrance recalculation for any
// journeys that depend on the scheduled resource.
func (c *Client) UpsertOrganizationScheduled(ctx context.Context, req *UpsertOrganizationScheduledRequest) (*ScheduledAccepted, error) {
	var accepted ScheduledAccepted
	if err := c.do(ctx, http.MethodPost, "/api/client/organizations/scheduled", req, &accepted); err != nil {
		return nil, err
	}
	return &accepted, nil
}

// DeleteOrganizationScheduled deletes all scheduled instances for an
// organization with the given resource name. This cancels any pending
// journey entrance states.
func (c *Client) DeleteOrganizationScheduled(ctx context.Context, req *DeleteOrganizationScheduledRequest) error {
	return c.do(ctx, http.MethodDelete, "/api/client/organizations/scheduled", req, nil)
}
