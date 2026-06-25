package lunogram_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	lunogram "github.com/lunogram/go-sdk"
)

func TestRegisterDevice(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()

	_, err := client.UpsertUser(ctx, &lunogram.UpsertUserRequest{
		Identifier: []lunogram.ExternalID{{ExternalID: "device_user_1"}},
	})
	require.NoError(t, err, "UpsertUser for device target should succeed")

	os := lunogram.DeviceOSWeb
	err = client.RegisterDevice(ctx, &lunogram.DeviceRegistration{
		Identifier: []lunogram.ExternalID{{ExternalID: "device_user_1"}},
		DeviceID:   "device_user_1_web",
		OS:         &os,
		Config: lunogram.DeviceConfig{
			Endpoint: lunogram.String("https://push.example.com/subscription"),
			Keys: &lunogram.DeviceKeys{
				P256dh: "BKey-p256dh-value",
				Auth:   "auth-secret",
			},
		},
	})
	require.NoError(t, err, "RegisterDevice should succeed")

	t.Cleanup(func() {
		_ = client.DeleteUser(ctx, &lunogram.DeleteUserRequest{
			Identifier: []lunogram.ExternalID{{ExternalID: "device_user_1"}},
		})
	})
}
