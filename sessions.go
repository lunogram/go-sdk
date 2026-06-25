package lunogram

import (
	"context"
	"net/http"
	"net/url"
)

// CreateSession mints a short-lived session token for an end user, to be used
// from the client. It is called server-side with an API key; the session's
// permissions are defined by the session auth method (policy) identified by
// authMethodID.
func (c *Client) CreateSession(ctx context.Context, authMethodID string, req *CreateSessionRequest) (*SessionToken, error) {
	var token SessionToken
	path := "/auth-methods/" + url.PathEscape(authMethodID) + "/sessions"
	if err := c.do(ctx, http.MethodPost, path, req, &token); err != nil {
		return nil, err
	}
	return &token, nil
}
