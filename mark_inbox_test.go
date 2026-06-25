package lunogram_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	lunogram "github.com/lunogram/go-sdk"
)

// A syntactically valid message UUID. The mark read/archived endpoints accept
// the reference and process it asynchronously (202), so a well-formed id is
// enough to exercise the endpoint wiring without racing the async inbox write.
const markMessageID = "11111111-2222-4333-8444-555555555555"

func TestUserInboxMarkReadArchived(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()

	_, err := client.UpsertUser(ctx, &lunogram.UpsertUserRequest{
		Identifier: []lunogram.ExternalID{{ExternalID: "inbox_mark_user"}},
	})
	require.NoError(t, err, "UpsertUser for inbox mark target should succeed")

	err = client.PostUserInboxMessages(ctx, []lunogram.InboxMessageCreate{
		{
			Target:     []lunogram.ExternalID{{ExternalID: "inbox_mark_user"}},
			Identifier: lunogram.ExternalID{ExternalID: "inbox_mark_msg_1"},
			Channel:    lunogram.ChannelInbox,
			Content:    json.RawMessage(`{"title":"Hi"}`),
		},
	})
	require.NoError(t, err, "PostUserInboxMessages should succeed")

	refs := []lunogram.InboxMessageRef{{
		Target:    []lunogram.ExternalID{{ExternalID: "inbox_mark_user"}},
		MessageID: markMessageID,
	}}

	require.NoError(t, client.MarkUserInboxRead(ctx, refs), "MarkUserInboxRead should succeed")
	require.NoError(t, client.MarkUserInboxArchived(ctx, refs), "MarkUserInboxArchived should succeed")

	t.Cleanup(func() {
		_ = client.DeleteUser(ctx, &lunogram.DeleteUserRequest{
			Identifier: []lunogram.ExternalID{{ExternalID: "inbox_mark_user"}},
		})
	})
}

func TestOrganizationInboxMarkReadArchived(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()

	_, err := client.UpsertOrganization(ctx, &lunogram.UpsertOrganizationRequest{
		Identifier: []lunogram.ExternalID{{ExternalID: "inbox_mark_org"}},
	})
	require.NoError(t, err, "UpsertOrganization for inbox mark target should succeed")

	err = client.PostOrganizationInboxMessages(ctx, []lunogram.OrganizationInboxMessageCreate{
		{
			Target:     []lunogram.ExternalID{{ExternalID: "inbox_mark_org"}},
			Identifier: lunogram.ExternalID{ExternalID: "inbox_mark_org_msg_1"},
			Channel:    lunogram.ChannelInbox,
			Content:    json.RawMessage(`{"title":"Hi"}`),
		},
	})
	require.NoError(t, err, "PostOrganizationInboxMessages should succeed")

	refs := []lunogram.OrganizationInboxMessageRef{{
		Target:    []lunogram.ExternalID{{ExternalID: "inbox_mark_org"}},
		MessageID: markMessageID,
	}}

	require.NoError(t, client.MarkOrganizationInboxRead(ctx, refs), "MarkOrganizationInboxRead should succeed")
	require.NoError(t, client.MarkOrganizationInboxArchived(ctx, refs), "MarkOrganizationInboxArchived should succeed")

	t.Cleanup(func() {
		_ = client.DeleteOrganization(ctx, &lunogram.DeleteOrganizationRequest{
			Identifier: []lunogram.ExternalID{{ExternalID: "inbox_mark_org"}},
		})
	})
}
