package lunogram_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	lunogram "github.com/lunogram/go-sdk"
)

func TestUpsertOrganization(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()

	org, err := client.UpsertOrganization(ctx, &lunogram.UpsertOrganizationRequest{
		Identifier: []lunogram.ExternalID{
			{ExternalID: "test_org_1"},
		},
		Name: lunogram.String("Acme Corp"),
		Data: map[string]any{
			"plan":     "enterprise",
			"industry": "technology",
		},
	})
	require.NoError(t, err, "UpsertOrganization (create) should succeed")
	assert.NotEmpty(t, org.ID, "organization ID should be set")
	assert.Equal(t, "Acme Corp", org.Name)

	// Update the same organization with new data.
	updated, err := client.UpsertOrganization(ctx, &lunogram.UpsertOrganizationRequest{
		Identifier: []lunogram.ExternalID{
			{ExternalID: "test_org_1"},
		},
		Name: lunogram.String("Acme Corporation"),
		Data: map[string]any{
			"plan":      "enterprise",
			"industry":  "technology",
			"employees": 500,
		},
	})
	require.NoError(t, err, "UpsertOrganization (update) should succeed")
	assert.Equal(t, org.ID, updated.ID, "organization ID should remain the same after update")
	assert.Equal(t, "Acme Corporation", updated.Name)

	t.Cleanup(func() {
		_ = client.DeleteOrganization(ctx, &lunogram.DeleteOrganizationRequest{
			Identifier: []lunogram.ExternalID{
				{ExternalID: "test_org_1"},
			},
		})
	})
}

func TestUpsertOrganizationWithMultipleIdentifiers(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()

	org, err := client.UpsertOrganization(ctx, &lunogram.UpsertOrganizationRequest{
		Identifier: []lunogram.ExternalID{
			{Source: "default", ExternalID: "multi_id_org"},
			{Source: "salesforce", ExternalID: "sf_acc_456"},
		},
		Name: lunogram.String("Multi-ID Org"),
	})
	require.NoError(t, err, "UpsertOrganization with multiple identifiers should succeed")
	assert.NotEmpty(t, org.ID)
	assert.GreaterOrEqual(t, len(org.Identifier), 2, "should have at least 2 identifiers")

	t.Cleanup(func() {
		_ = client.DeleteOrganization(ctx, &lunogram.DeleteOrganizationRequest{
			Identifier: []lunogram.ExternalID{
				{ExternalID: "multi_id_org"},
			},
		})
	})
}

func TestAddAndRemoveOrganizationUser(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()

	// Create an organization and a user to associate.
	_, err := client.UpsertOrganization(ctx, &lunogram.UpsertOrganizationRequest{
		Identifier: []lunogram.ExternalID{
			{ExternalID: "org_membership_test"},
		},
		Name: lunogram.String("Membership Org"),
	})
	require.NoError(t, err, "UpsertOrganization should succeed")

	_, err = client.UpsertUser(ctx, &lunogram.UpsertUserRequest{
		Identifier: []lunogram.ExternalID{
			{ExternalID: "org_member_user"},
		},
		Email: lunogram.String("member@example.com"),
	})
	require.NoError(t, err, "UpsertUser should succeed")

	// Add user to organization.
	err = client.AddOrganizationUser(ctx, &lunogram.OrganizationUserRequest{
		Organization: lunogram.OrganizationRef{
			Identifier: []lunogram.ExternalID{
				{ExternalID: "org_membership_test"},
			},
		},
		User: lunogram.UserRef{
			Identifier: []lunogram.ExternalID{
				{ExternalID: "org_member_user"},
			},
		},
		Data: map[string]any{
			"role":       "admin",
			"department": "engineering",
		},
	})
	require.NoError(t, err, "AddOrganizationUser should succeed")

	// Remove user from organization.
	err = client.RemoveOrganizationUser(ctx, &lunogram.RemoveOrganizationUserRequest{
		Organization: lunogram.OrganizationRef{
			Identifier: []lunogram.ExternalID{
				{ExternalID: "org_membership_test"},
			},
		},
		User: lunogram.UserRef{
			Identifier: []lunogram.ExternalID{
				{ExternalID: "org_member_user"},
			},
		},
	})
	require.NoError(t, err, "RemoveOrganizationUser should succeed")

	t.Cleanup(func() {
		_ = client.DeleteUser(ctx, &lunogram.DeleteUserRequest{
			Identifier: []lunogram.ExternalID{
				{ExternalID: "org_member_user"},
			},
		})
		_ = client.DeleteOrganization(ctx, &lunogram.DeleteOrganizationRequest{
			Identifier: []lunogram.ExternalID{
				{ExternalID: "org_membership_test"},
			},
		})
	})
}

func TestPostOrganizationEvents(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()

	// Ensure the organization exists before sending events.
	_, err := client.UpsertOrganization(ctx, &lunogram.UpsertOrganizationRequest{
		Identifier: []lunogram.ExternalID{
			{ExternalID: "org_event_target"},
		},
		Name: lunogram.String("Event Org"),
	})
	require.NoError(t, err, "UpsertOrganization for event target should succeed")

	// Send a single event.
	err = client.PostOrganizationEvents(ctx, []lunogram.OrganizationEvent{
		{
			Name: "subscription_upgraded",
			Identifier: []lunogram.ExternalID{
				{ExternalID: "org_event_target"},
			},
			Data: map[string]any{
				"from_plan": "pro",
				"to_plan":   "enterprise",
			},
		},
	})
	require.NoError(t, err, "PostOrganizationEvents (single) should succeed")

	// Send multiple events in a batch.
	err = client.PostOrganizationEvents(ctx, []lunogram.OrganizationEvent{
		{
			Name: "invoice_paid",
			Identifier: []lunogram.ExternalID{
				{ExternalID: "org_event_target"},
			},
			Data: map[string]any{
				"amount":     999.00,
				"invoice_id": "inv_abc123",
			},
		},
		{
			Name: "seat_added",
			Identifier: []lunogram.ExternalID{
				{ExternalID: "org_event_target"},
			},
			Data: map[string]any{
				"total_seats": 25,
			},
		},
	})
	require.NoError(t, err, "PostOrganizationEvents (batch) should succeed")

	t.Cleanup(func() {
		_ = client.DeleteOrganization(ctx, &lunogram.DeleteOrganizationRequest{
			Identifier: []lunogram.ExternalID{
				{ExternalID: "org_event_target"},
			},
		})
	})
}

func TestPostOrganizationEventsWithMatch(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()

	// Create an organization with a matchable attribute.
	_, err := client.UpsertOrganization(ctx, &lunogram.UpsertOrganizationRequest{
		Identifier: []lunogram.ExternalID{
			{ExternalID: "match_event_org"},
		},
		Name: lunogram.String("Matchable Org"),
		Data: map[string]any{
			"plan": "enterprise",
		},
	})
	require.NoError(t, err, "UpsertOrganization for match event target should succeed")

	// Send event using match instead of identifier.
	err = client.PostOrganizationEvents(ctx, []lunogram.OrganizationEvent{
		{
			Name: "feature_rollout",
			Match: map[string]any{
				"plan": "enterprise",
			},
			Data: map[string]any{
				"feature": "sso",
			},
		},
	})
	require.NoError(t, err, "PostOrganizationEvents with match should succeed")

	t.Cleanup(func() {
		_ = client.DeleteOrganization(ctx, &lunogram.DeleteOrganizationRequest{
			Identifier: []lunogram.ExternalID{
				{ExternalID: "match_event_org"},
			},
		})
	})
}

func TestDeleteOrganization(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()

	// Create an organization to delete.
	_, err := client.UpsertOrganization(ctx, &lunogram.UpsertOrganizationRequest{
		Identifier: []lunogram.ExternalID{
			{ExternalID: "delete_me_org"},
		},
		Name: lunogram.String("Delete Me Org"),
	})
	require.NoError(t, err, "UpsertOrganization should succeed")

	err = client.DeleteOrganization(ctx, &lunogram.DeleteOrganizationRequest{
		Identifier: []lunogram.ExternalID{
			{ExternalID: "delete_me_org"},
		},
	})
	require.NoError(t, err, "DeleteOrganization should succeed")
}
