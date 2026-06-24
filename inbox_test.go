package lunogram_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	lunogram "github.com/lunogram/go-sdk"
)

func TestUserInbox(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()

	// Ensure the recipient exists.
	_, err := client.UpsertUser(ctx, &lunogram.UpsertUserRequest{
		Identifier: []lunogram.ExternalID{
			{ExternalID: "inbox_user_1"},
		},
		Email: lunogram.String("inbox@example.com"),
	})
	require.NoError(t, err, "UpsertUser for inbox target should succeed")

	// Create an inbox message.
	err = client.PostUserInboxMessages(ctx, []lunogram.InboxMessageCreate{
		{
			Target:     []lunogram.ExternalID{{ExternalID: "inbox_user_1"}},
			Identifier: lunogram.ExternalID{ExternalID: "inbox_user_msg_1"},
			Channel:    lunogram.ChannelInbox,
			Content:    json.RawMessage(`{"title":"Welcome","body":"Hello"}`),
			Tags:       []string{"onboarding"},
		},
	})
	require.NoError(t, err, "PostUserInboxMessages should succeed")

	// Query the inbox.
	list, err := client.GetUserInbox(ctx, &lunogram.InboxQuery{
		Source:     "default",
		ExternalID: "inbox_user_1",
		Channel:    lunogram.ChannelInbox,
	})
	require.NoError(t, err, "GetUserInbox should succeed")
	require.NotNil(t, list)

	// Count the inbox.
	_, err = client.GetUserInboxCount(ctx, &lunogram.InboxCountQuery{
		Source:     "default",
		ExternalID: "inbox_user_1",
		Channel:    lunogram.ChannelInbox,
	})
	require.NoError(t, err, "GetUserInboxCount should succeed")

	t.Cleanup(func() {
		_ = client.DeleteUser(ctx, &lunogram.DeleteUserRequest{
			Identifier: []lunogram.ExternalID{
				{ExternalID: "inbox_user_1"},
			},
		})
	})
}

func TestOrganizationInbox(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()

	// Ensure the recipient exists.
	_, err := client.UpsertOrganization(ctx, &lunogram.UpsertOrganizationRequest{
		Identifier: []lunogram.ExternalID{
			{ExternalID: "inbox_org_1"},
		},
		Name: lunogram.String("Inbox Org"),
	})
	require.NoError(t, err, "UpsertOrganization for inbox target should succeed")

	// Create an inbox message.
	err = client.PostOrganizationInboxMessages(ctx, []lunogram.OrganizationInboxMessageCreate{
		{
			Target:     []lunogram.ExternalID{{ExternalID: "inbox_org_1"}},
			Identifier: lunogram.ExternalID{ExternalID: "inbox_org_msg_1"},
			Channel:    lunogram.ChannelInbox,
			Content:    json.RawMessage(`{"title":"Renewal"}`),
		},
	})
	require.NoError(t, err, "PostOrganizationInboxMessages should succeed")

	// Query the inbox.
	_, err = client.GetOrganizationInbox(ctx, &lunogram.InboxQuery{
		Source:     "default",
		ExternalID: "inbox_org_1",
		Channel:    lunogram.ChannelInbox,
	})
	require.NoError(t, err, "GetOrganizationInbox should succeed")

	// Count the inbox.
	_, err = client.GetOrganizationInboxCount(ctx, &lunogram.InboxCountQuery{
		Source:     "default",
		ExternalID: "inbox_org_1",
		Channel:    lunogram.ChannelInbox,
	})
	require.NoError(t, err, "GetOrganizationInboxCount should succeed")

	t.Cleanup(func() {
		_ = client.DeleteOrganization(ctx, &lunogram.DeleteOrganizationRequest{
			Identifier: []lunogram.ExternalID{
				{ExternalID: "inbox_org_1"},
			},
		})
	})
}
