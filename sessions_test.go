package lunogram_test

import (
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	lunogram "github.com/lunogram/go-sdk"
)

// TestCreateSession exercises the session-minting endpoint. It needs a session
// auth method (policy) to mint against, supplied via LUNOGRAM_AUTH_METHOD_ID;
// the test skips when that is not set (in addition to the usual credential gate).
func TestCreateSession(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()

	authMethodID := os.Getenv("LUNOGRAM_AUTH_METHOD_ID")
	if authMethodID == "" {
		t.Skip("LUNOGRAM_AUTH_METHOD_ID is not set; skipping session test")
	}

	_, err := client.UpsertUser(ctx, &lunogram.UpsertUserRequest{
		Identifier: []lunogram.ExternalID{{ExternalID: "session_user_1"}},
	})
	require.NoError(t, err, "UpsertUser for session subject should succeed")

	token, err := client.CreateSession(ctx, authMethodID, &lunogram.CreateSessionRequest{
		UserID: "session_user_1",
	})
	require.NoError(t, err, "CreateSession should succeed")
	require.NotNil(t, token)
	assert.NotEmpty(t, token.Token, "session token should be set")
	assert.False(t, token.ExpiresAt.IsZero(), "session token should have an expiry")

	t.Cleanup(func() {
		_ = client.DeleteUser(ctx, &lunogram.DeleteUserRequest{
			Identifier: []lunogram.ExternalID{{ExternalID: "session_user_1"}},
		})
	})
}
