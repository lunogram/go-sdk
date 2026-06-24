package lunogram

import (
	"context"
	"net/http"
)

// UpsertOrganization creates or updates an organization by external identifier(s).
func (c *Client) UpsertOrganization(ctx context.Context, req *UpsertOrganizationRequest) (*Organization, error) {
	var org Organization
	if err := c.do(ctx, http.MethodPost, "/organizations", req, &org); err != nil {
		return nil, err
	}
	return &org, nil
}

// DeleteOrganization deletes an organization and removes all its memberships.
func (c *Client) DeleteOrganization(ctx context.Context, req *DeleteOrganizationRequest) error {
	return c.do(ctx, http.MethodDelete, "/organizations", req, nil)
}

// AddOrganizationUser adds a user to an organization with optional
// organization-specific data (e.g. role, department).
func (c *Client) AddOrganizationUser(ctx context.Context, req *OrganizationUserRequest) error {
	return c.do(ctx, http.MethodPost, "/organizations/users", req, nil)
}

// RemoveOrganizationUser removes a user from an organization.
func (c *Client) RemoveOrganizationUser(ctx context.Context, req *RemoveOrganizationUserRequest) error {
	return c.do(ctx, http.MethodDelete, "/organizations/users", req, nil)
}

// PostOrganizationEvents sends one or more events for organizations.
// Events are processed asynchronously and can trigger journeys for all
// users in the targeted organization(s).
func (c *Client) PostOrganizationEvents(ctx context.Context, events []OrganizationEvent) error {
	return c.do(ctx, http.MethodPost, "/organizations/events", events, nil)
}

// PostOrganizationInboxMessages creates one or more inbox messages for
// organizations. Messages are processed asynchronously.
func (c *Client) PostOrganizationInboxMessages(ctx context.Context, messages []OrganizationInboxMessageCreate) error {
	return c.do(ctx, http.MethodPost, "/organizations/inbox", messages, nil)
}

// GetOrganizationInbox returns visible, non-expired inbox messages for the
// organization identified by the query's source and external ID. Source,
// ExternalID, and Channel are required.
func (c *Client) GetOrganizationInbox(ctx context.Context, query *InboxQuery) (*InboxMessageList, error) {
	var list InboxMessageList
	if err := c.do(ctx, http.MethodGet, "/organizations/inbox?"+query.values().Encode(), nil, &list); err != nil {
		return nil, err
	}
	return &list, nil
}

// GetOrganizationInboxCount returns unread and total visible inbox message
// counts for the organization identified by the query. Source, ExternalID, and
// Channel are required.
func (c *Client) GetOrganizationInboxCount(ctx context.Context, query *InboxCountQuery) (*InboxCount, error) {
	var count InboxCount
	if err := c.do(ctx, http.MethodGet, "/organizations/inbox/count?"+query.values().Encode(), nil, &count); err != nil {
		return nil, err
	}
	return &count, nil
}

// MarkOrganizationInboxRead marks one or more organization inbox messages as
// read. The events are processed asynchronously.
func (c *Client) MarkOrganizationInboxRead(ctx context.Context, messages []OrganizationInboxMessageRef) error {
	return c.do(ctx, http.MethodPost, "/organizations/inbox/read", messages, nil)
}

// MarkOrganizationInboxArchived marks one or more organization inbox messages as
// archived. The events are processed asynchronously.
func (c *Client) MarkOrganizationInboxArchived(ctx context.Context, messages []OrganizationInboxMessageRef) error {
	return c.do(ctx, http.MethodPost, "/organizations/inbox/archived", messages, nil)
}
