package lunogram

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// UpsertUser creates or updates a user profile. The user is identified by
// one or more external identifiers. If a user with any of the given identifiers
// already exists, it is updated; otherwise a new user is created.
func (c *Client) UpsertUser(ctx context.Context, req *UpsertUserRequest) (*User, error) {
	var user User
	if err := c.do(ctx, http.MethodPost, "/api/client/users", req, &user); err != nil {
		return nil, err
	}
	return &user, nil
}

// DeleteUser deletes a user by their external identifier(s).
func (c *Client) DeleteUser(ctx context.Context, req *DeleteUserRequest) error {
	return c.do(ctx, http.MethodDelete, "/api/client/users", req, nil)
}

// PostUserEvents sends one or more events for users. Events are processed
// asynchronously and can trigger journeys or update virtual lists.
//
// Each event is handled independently: if one fails, others may still succeed.
func (c *Client) PostUserEvents(ctx context.Context, events []Event) error {
	return c.do(ctx, http.MethodPost, "/api/client/users/events", events, nil)
}

// PostUserInboxMessages creates one or more inbox messages for users.
func (c *Client) PostUserInboxMessages(ctx context.Context, req *PostUserInboxMessagesRequest) error {
	return c.do(ctx, http.MethodPost, "/api/client/users/inbox", req, nil)
}

// GetUserInbox retrieves visible, non-expired inbox messages for a user.
func (c *Client) GetUserInbox(ctx context.Context, query *UserInboxQuery) (*InboxMessageList, error) {
	path := "/api/client/users/inbox"
	if values := userInboxQueryValues(query); len(values) > 0 {
		path += "?" + values.Encode()
	}

	var list InboxMessageList
	if err := c.do(ctx, http.MethodGet, path, nil, &list); err != nil {
		return nil, err
	}
	return &list, nil
}

// GetUserInboxCount retrieves unread and total inbox message counts for a user.
func (c *Client) GetUserInboxCount(ctx context.Context, query *UserInboxQuery) (*InboxCount, error) {
	path := "/api/client/users/inbox/count"
	if values := userInboxQueryValues(query); len(values) > 0 {
		path += "?" + values.Encode()
	}

	var count InboxCount
	if err := c.do(ctx, http.MethodGet, path, nil, &count); err != nil {
		return nil, err
	}
	return &count, nil
}

// PostUserInboxOpened marks one or more inbox messages as opened.
func (c *Client) PostUserInboxOpened(ctx context.Context, events *UserInboxMessageEvents) error {
	return c.do(ctx, http.MethodPost, "/api/client/users/inbox/opened", events, nil)
}

// PostUserInboxArchived marks one or more inbox messages as archived.
func (c *Client) PostUserInboxArchived(ctx context.Context, events *UserInboxMessageEvents) error {
	return c.do(ctx, http.MethodPost, "/api/client/users/inbox/archived", events, nil)
}

func userInboxQueryValues(query *UserInboxQuery) url.Values {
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
