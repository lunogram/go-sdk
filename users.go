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
