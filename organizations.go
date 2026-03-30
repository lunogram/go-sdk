package lunogram

import (
	"context"
	"net/http"
)

// UpsertOrganization creates or updates an organization by external identifier(s).
func (c *Client) UpsertOrganization(ctx context.Context, req *UpsertOrganizationRequest) (*Organization, error) {
	var org Organization
	if err := c.do(ctx, http.MethodPost, "/api/client/organizations", req, &org); err != nil {
		return nil, err
	}
	return &org, nil
}

// DeleteOrganization deletes an organization and removes all its memberships.
func (c *Client) DeleteOrganization(ctx context.Context, req *DeleteOrganizationRequest) error {
	return c.do(ctx, http.MethodDelete, "/api/client/organizations", req, nil)
}

// AddOrganizationUser adds a user to an organization with optional
// organization-specific data (e.g. role, department).
func (c *Client) AddOrganizationUser(ctx context.Context, req *OrganizationUserRequest) error {
	return c.do(ctx, http.MethodPost, "/api/client/organizations/users", req, nil)
}

// RemoveOrganizationUser removes a user from an organization.
func (c *Client) RemoveOrganizationUser(ctx context.Context, req *RemoveOrganizationUserRequest) error {
	return c.do(ctx, http.MethodDelete, "/api/client/organizations/users", req, nil)
}

// PostOrganizationEvents sends one or more events for organizations.
// Events are processed asynchronously and can trigger journeys for all
// users in the targeted organization(s).
func (c *Client) PostOrganizationEvents(ctx context.Context, events []OrganizationEvent) error {
	return c.do(ctx, http.MethodPost, "/api/client/organizations/events", events, nil)
}
