package lunogram

import (
	"context"
	"net/http"
)

// UpsertUser creates or updates a user profile. The user is identified by
// one or more external identifiers. If a user with any of the given identifiers
// already exists, it is updated; otherwise a new user is created.
func (c *Client) UpsertUser(ctx context.Context, req *UpsertUserRequest) (*User, error) {
	var user User
	if err := c.do(ctx, http.MethodPost, "/users", req, &user); err != nil {
		return nil, err
	}
	return &user, nil
}

// DeleteUser deletes a user by their external identifier(s).
func (c *Client) DeleteUser(ctx context.Context, req *DeleteUserRequest) error {
	return c.do(ctx, http.MethodDelete, "/users", req, nil)
}

// PostUserEvents sends one or more events for users. Events are processed
// asynchronously and can trigger journeys or update virtual lists.
//
// Each event is handled independently: if one fails, others may still succeed.
func (c *Client) PostUserEvents(ctx context.Context, events []Event) error {
	return c.do(ctx, http.MethodPost, "/users/events", events, nil)
}

// PostUserInboxMessages creates one or more inbox messages for users. Messages
// are processed asynchronously.
func (c *Client) PostUserInboxMessages(ctx context.Context, messages []InboxMessageCreate) error {
	return c.do(ctx, http.MethodPost, "/users/inbox", messages, nil)
}

// GetUserInbox returns visible, non-expired inbox messages for the user
// identified by the query's source and external ID. Source, ExternalID, and
// Channel are required.
func (c *Client) GetUserInbox(ctx context.Context, query *InboxQuery) (*InboxMessageList, error) {
	var list InboxMessageList
	if err := c.do(ctx, http.MethodGet, "/users/inbox?"+query.values().Encode(), nil, &list); err != nil {
		return nil, err
	}
	return &list, nil
}

// GetUserInboxCount returns unread and total visible inbox message counts for
// the user identified by the query. Source, ExternalID, and Channel are required.
func (c *Client) GetUserInboxCount(ctx context.Context, query *InboxCountQuery) (*InboxCount, error) {
	var count InboxCount
	if err := c.do(ctx, http.MethodGet, "/users/inbox/count?"+query.values().Encode(), nil, &count); err != nil {
		return nil, err
	}
	return &count, nil
}

// MarkUserInboxRead marks one or more user inbox messages as read. The events
// are processed asynchronously.
func (c *Client) MarkUserInboxRead(ctx context.Context, messages []InboxMessageRef) error {
	return c.do(ctx, http.MethodPost, "/users/inbox/read", messages, nil)
}

// MarkUserInboxArchived marks one or more user inbox messages as archived. The
// events are processed asynchronously.
func (c *Client) MarkUserInboxArchived(ctx context.Context, messages []InboxMessageRef) error {
	return c.do(ctx, http.MethodPost, "/users/inbox/archived", messages, nil)
}
