package lunogram

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"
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

// PostOrganizationInboxMessages creates one or more inbox messages for organizations.
func (c *Client) PostOrganizationInboxMessages(ctx context.Context, req *PostOrganizationInboxMessagesRequest) error {
	return c.do(ctx, http.MethodPost, "/api/client/organizations/inbox", req, nil)
}

// GetOrganizationInbox retrieves visible, non-expired inbox messages for an organization.
func (c *Client) GetOrganizationInbox(ctx context.Context, query *OrganizationInboxQuery) (*InboxMessageList, error) {
	path := "/api/client/organizations/inbox"
	if values := organizationInboxQueryValues(query); len(values) > 0 {
		path += "?" + values.Encode()
	}

	var list InboxMessageList
	if err := c.do(ctx, http.MethodGet, path, nil, &list); err != nil {
		return nil, err
	}
	return &list, nil
}

// GetOrganizationInboxCount retrieves unread and total inbox message counts for an organization.
func (c *Client) GetOrganizationInboxCount(ctx context.Context, query *OrganizationInboxQuery) (*InboxCount, error) {
	path := "/api/client/organizations/inbox/count"
	if values := organizationInboxQueryValues(query); len(values) > 0 {
		path += "?" + values.Encode()
	}

	var count InboxCount
	if err := c.do(ctx, http.MethodGet, path, nil, &count); err != nil {
		return nil, err
	}
	return &count, nil
}

// PostOrganizationInboxOpened marks one or more organization inbox messages as opened.
func (c *Client) PostOrganizationInboxOpened(ctx context.Context, events *OrganizationInboxMessageEvents) error {
	return c.do(ctx, http.MethodPost, "/api/client/organizations/inbox/opened", events, nil)
}

// PostOrganizationInboxArchived marks one or more organization inbox messages as archived.
func (c *Client) PostOrganizationInboxArchived(ctx context.Context, events *OrganizationInboxMessageEvents) error {
	return c.do(ctx, http.MethodPost, "/api/client/organizations/inbox/archived", events, nil)
}

func organizationInboxQueryValues(query *OrganizationInboxQuery) url.Values {
	values := url.Values{}
	if query == nil {
		return values
	}
	if query.Source != "" {
		values.Set("source", query.Source)
	}
	if query.ExternalID != "" {
		values.Set("external_id", query.ExternalID)
	}
	if query.Status != nil {
		values.Set("status", string(*query.Status))
	}
	if len(query.Tags) > 0 {
		values.Set("tags", strings.Join(query.Tags, ","))
	}
	if query.MessageSource != nil {
		values.Set("message_source", *query.MessageSource)
	}
	if query.Priority != nil {
		values.Set("priority", strconv.Itoa(*query.Priority))
	}
	if query.Channel != "" {
		values.Set("channel", string(query.Channel))
	}
	if query.Limit != nil {
		values.Set("limit", strconv.Itoa(*query.Limit))
	}
	if query.Offset != nil {
		values.Set("offset", strconv.Itoa(*query.Offset))
	}
	return values
}
