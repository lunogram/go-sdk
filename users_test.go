package lunogram_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	lunogram "github.com/lunogram/go-sdk"
)

func TestUpsertUser(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()

	user, err := client.UpsertUser(ctx, &lunogram.UpsertUserRequest{
		Identifier: []lunogram.ExternalID{
			{ExternalID: "test_user_1"},
		},
		Email:    lunogram.String("test@example.com"),
		Phone:    lunogram.String("+31612345678"),
		Timezone: lunogram.String("Europe/Amsterdam"),
		Locale:   lunogram.String("nl-NL"),
		Data: map[string]any{
			"plan": "pro",
			"age":  30,
		},
	})
	require.NoError(t, err, "UpsertUser (create) should succeed")
	assert.NotEmpty(t, user.ID, "user ID should be set")
	assert.Equal(t, "test@example.com", user.Email)
	assert.Equal(t, "Europe/Amsterdam", user.Timezone)
	assert.Equal(t, "nl-NL", user.Locale)

	// Update the same user with new data.
	updated, err := client.UpsertUser(ctx, &lunogram.UpsertUserRequest{
		Identifier: []lunogram.ExternalID{
			{ExternalID: "test_user_1"},
		},
		Email: lunogram.String("updated@example.com"),
		Data: map[string]any{
			"plan": "enterprise",
		},
	})
	require.NoError(t, err, "UpsertUser (update) should succeed")
	assert.Equal(t, user.ID, updated.ID, "user ID should remain the same after update")
	assert.Equal(t, "updated@example.com", updated.Email)

	t.Cleanup(func() {
		_ = client.DeleteUser(ctx, &lunogram.DeleteUserRequest{
			Identifier: []lunogram.ExternalID{
				{ExternalID: "test_user_1"},
			},
		})
	})
}

func TestUpsertUserWithMultipleIdentifiers(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()

	user, err := client.UpsertUser(ctx, &lunogram.UpsertUserRequest{
		Identifier: []lunogram.ExternalID{
			{Source: "default", ExternalID: "multi_id_user"},
			{Source: "stripe", ExternalID: "cus_123abc"},
		},
		Email: lunogram.String("multi@example.com"),
	})
	require.NoError(t, err, "UpsertUser with multiple identifiers should succeed")
	assert.NotEmpty(t, user.ID)
	assert.GreaterOrEqual(t, len(user.Identifier), 2, "should have at least 2 identifiers")

	t.Cleanup(func() {
		_ = client.DeleteUser(ctx, &lunogram.DeleteUserRequest{
			Identifier: []lunogram.ExternalID{
				{ExternalID: "multi_id_user"},
			},
		})
	})
}

func TestUpsertUserWithMetadata(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()

	user, err := client.UpsertUser(ctx, &lunogram.UpsertUserRequest{
		Identifier: []lunogram.ExternalID{
			{
				ExternalID: "meta_user",
				Metadata: map[string]any{
					"imported_from": "csv",
					"batch":         42,
				},
			},
		},
		Email: lunogram.String("meta@example.com"),
	})
	require.NoError(t, err, "UpsertUser with metadata should succeed")
	assert.NotEmpty(t, user.ID)

	t.Cleanup(func() {
		_ = client.DeleteUser(ctx, &lunogram.DeleteUserRequest{
			Identifier: []lunogram.ExternalID{
				{ExternalID: "meta_user"},
			},
		})
	})
}

func TestPostUserEvents(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()

	// Ensure the user exists before sending events.
	_, err := client.UpsertUser(ctx, &lunogram.UpsertUserRequest{
		Identifier: []lunogram.ExternalID{
			{ExternalID: "event_user_1"},
		},
		Email: lunogram.String("events@example.com"),
	})
	require.NoError(t, err, "UpsertUser for event target should succeed")

	// Send a single event.
	err = client.PostUserEvents(ctx, []lunogram.Event{
		{
			Name: "purchase_completed",
			Identifier: []lunogram.ExternalID{
				{ExternalID: "event_user_1"},
			},
			Data: map[string]any{
				"product": "widget",
				"amount":  49.99,
			},
		},
	})
	require.NoError(t, err, "PostUserEvents (single) should succeed")

	// Send multiple events in a batch.
	err = client.PostUserEvents(ctx, []lunogram.Event{
		{
			Name: "page_viewed",
			Identifier: []lunogram.ExternalID{
				{ExternalID: "event_user_1"},
			},
			Data: map[string]any{
				"page": "/pricing",
			},
		},
		{
			Name: "button_clicked",
			Identifier: []lunogram.ExternalID{
				{ExternalID: "event_user_1"},
			},
			Data: map[string]any{
				"button": "upgrade",
			},
		},
	})
	require.NoError(t, err, "PostUserEvents (batch) should succeed")

	t.Cleanup(func() {
		_ = client.DeleteUser(ctx, &lunogram.DeleteUserRequest{
			Identifier: []lunogram.ExternalID{
				{ExternalID: "event_user_1"},
			},
		})
	})
}

func TestPostUserEventsWithMatch(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()

	// Create a user with a matchable attribute.
	_, err := client.UpsertUser(ctx, &lunogram.UpsertUserRequest{
		Identifier: []lunogram.ExternalID{
			{ExternalID: "match_event_user"},
		},
		Data: map[string]any{
			"plan": "pro",
		},
	})
	require.NoError(t, err, "UpsertUser for match event target should succeed")

	// Send event using match instead of identifier.
	err = client.PostUserEvents(ctx, []lunogram.Event{
		{
			Name: "plan_feature_used",
			Match: map[string]any{
				"plan": "pro",
			},
			Data: map[string]any{
				"feature": "advanced_analytics",
			},
		},
	})
	require.NoError(t, err, "PostUserEvents with match should succeed")

	t.Cleanup(func() {
		_ = client.DeleteUser(ctx, &lunogram.DeleteUserRequest{
			Identifier: []lunogram.ExternalID{
				{ExternalID: "match_event_user"},
			},
		})
	})
}

func TestDeleteUser(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()

	// Create a user to delete.
	_, err := client.UpsertUser(ctx, &lunogram.UpsertUserRequest{
		Identifier: []lunogram.ExternalID{
			{ExternalID: "delete_me_user"},
		},
		Email: lunogram.String("delete@example.com"),
	})
	require.NoError(t, err, "UpsertUser should succeed")

	err = client.DeleteUser(ctx, &lunogram.DeleteUserRequest{
		Identifier: []lunogram.ExternalID{
			{ExternalID: "delete_me_user"},
		},
	})
	require.NoError(t, err, "DeleteUser should succeed")
}
