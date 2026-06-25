package lunogram

import (
	"context"
	"net/http"
)

// GetVapidPublicKey returns the project's VAPID public key for Web Push.
func (c *Client) GetVapidPublicKey(ctx context.Context) (*VapidPublicKey, error) {
	var key VapidPublicKey
	if err := c.do(ctx, http.MethodGet, "/push/vapid", nil, &key); err != nil {
		return nil, err
	}
	return &key, nil
}
