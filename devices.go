package lunogram

import (
	"context"
	"net/http"
)

// RegisterDevice registers or updates a device's push subscription for a user.
// The user is identified by the registration's Identifier.
func (c *Client) RegisterDevice(ctx context.Context, req *DeviceRegistration) error {
	return c.do(ctx, http.MethodPost, "/users/devices", req, nil)
}
