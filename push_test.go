package lunogram_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetVapidPublicKey(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()

	key, err := client.GetVapidPublicKey(ctx)
	require.NoError(t, err, "GetVapidPublicKey should succeed")
	require.NotNil(t, key)
	assert.NotEmpty(t, key.PublicKey, "VAPID public key should be set")
}
