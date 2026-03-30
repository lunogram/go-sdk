package lunogram_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	lunogram "github.com/lunogram/go-sdk"
)

func TestUpsertUserScheduled(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()

	// Ensure the user exists before creating a schedule.
	_, err := client.UpsertUser(ctx, &lunogram.UpsertUserRequest{
		Identifier: []lunogram.ExternalID{
			{ExternalID: "scheduled_user_1"},
		},
		Email: lunogram.String("scheduled@example.com"),
	})
	require.NoError(t, err, "UpsertUser for scheduled target should succeed")

	scheduledAt := time.Now().Add(24 * time.Hour).UTC().Truncate(time.Second)

	accepted, err := client.UpsertUserScheduled(ctx, &lunogram.UpsertUserScheduledRequest{
		Name: "renewal_date",
		Identifier: []lunogram.ExternalID{
			{ExternalID: "scheduled_user_1"},
		},
		ScheduledAt: &scheduledAt,
		Data: map[string]any{
			"plan":   "pro",
			"amount": 49.99,
		},
	})
	require.NoError(t, err, "UpsertUserScheduled should succeed")
	assert.NotEmpty(t, accepted.ID, "scheduled resource ID should be set")
	assert.Equal(t, "renewal_date", accepted.Name)

	t.Cleanup(func() {
		_ = client.DeleteUserScheduled(ctx, &lunogram.DeleteUserScheduledRequest{
			Name: "renewal_date",
			Identifier: []lunogram.ExternalID{
				{ExternalID: "scheduled_user_1"},
			},
		})
		_ = client.DeleteUser(ctx, &lunogram.DeleteUserRequest{
			Identifier: []lunogram.ExternalID{
				{ExternalID: "scheduled_user_1"},
			},
		})
	})
}

func TestUpsertUserScheduledRecurring(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()

	_, err := client.UpsertUser(ctx, &lunogram.UpsertUserRequest{
		Identifier: []lunogram.ExternalID{
			{ExternalID: "recurring_user"},
		},
		Email: lunogram.String("recurring@example.com"),
	})
	require.NoError(t, err, "UpsertUser should succeed")

	startAt := time.Now().Add(1 * time.Hour).UTC().Truncate(time.Second)

	accepted, err := client.UpsertUserScheduled(ctx, &lunogram.UpsertUserScheduledRequest{
		Name: "weekly_digest",
		Identifier: []lunogram.ExternalID{
			{ExternalID: "recurring_user"},
		},
		StartAt:  &startAt,
		Interval: lunogram.String("168h"),
		Data: map[string]any{
			"type": "digest",
		},
	})
	require.NoError(t, err, "UpsertUserScheduled (recurring) should succeed")
	assert.NotEmpty(t, accepted.ID)
	assert.Equal(t, "weekly_digest", accepted.Name)

	t.Cleanup(func() {
		_ = client.DeleteUserScheduled(ctx, &lunogram.DeleteUserScheduledRequest{
			Name: "weekly_digest",
			Identifier: []lunogram.ExternalID{
				{ExternalID: "recurring_user"},
			},
		})
		_ = client.DeleteUser(ctx, &lunogram.DeleteUserRequest{
			Identifier: []lunogram.ExternalID{
				{ExternalID: "recurring_user"},
			},
		})
	})
}

func TestDeleteUserScheduled(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()

	_, err := client.UpsertUser(ctx, &lunogram.UpsertUserRequest{
		Identifier: []lunogram.ExternalID{
			{ExternalID: "delete_sched_user"},
		},
	})
	require.NoError(t, err, "UpsertUser should succeed")

	scheduledAt := time.Now().Add(48 * time.Hour).UTC().Truncate(time.Second)

	_, err = client.UpsertUserScheduled(ctx, &lunogram.UpsertUserScheduledRequest{
		Name: "to_be_deleted",
		Identifier: []lunogram.ExternalID{
			{ExternalID: "delete_sched_user"},
		},
		ScheduledAt: &scheduledAt,
	})
	require.NoError(t, err, "UpsertUserScheduled should succeed")

	err = client.DeleteUserScheduled(ctx, &lunogram.DeleteUserScheduledRequest{
		Name: "to_be_deleted",
		Identifier: []lunogram.ExternalID{
			{ExternalID: "delete_sched_user"},
		},
	})
	require.NoError(t, err, "DeleteUserScheduled should succeed")

	t.Cleanup(func() {
		_ = client.DeleteUser(ctx, &lunogram.DeleteUserRequest{
			Identifier: []lunogram.ExternalID{
				{ExternalID: "delete_sched_user"},
			},
		})
	})
}

func TestUpsertOrganizationScheduled(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()

	// Ensure the organization exists before creating a schedule.
	_, err := client.UpsertOrganization(ctx, &lunogram.UpsertOrganizationRequest{
		Identifier: []lunogram.ExternalID{
			{ExternalID: "scheduled_org_1"},
		},
		Name: lunogram.String("Scheduled Org"),
	})
	require.NoError(t, err, "UpsertOrganization for scheduled target should succeed")

	scheduledAt := time.Now().Add(72 * time.Hour).UTC().Truncate(time.Second)

	accepted, err := client.UpsertOrganizationScheduled(ctx, &lunogram.UpsertOrganizationScheduledRequest{
		Name: "contract_renewal",
		Identifier: []lunogram.ExternalID{
			{ExternalID: "scheduled_org_1"},
		},
		ScheduledAt: &scheduledAt,
		Data: map[string]any{
			"contract_value": 10000,
			"currency":       "EUR",
		},
	})
	require.NoError(t, err, "UpsertOrganizationScheduled should succeed")
	assert.NotEmpty(t, accepted.ID, "scheduled resource ID should be set")
	assert.Equal(t, "contract_renewal", accepted.Name)

	t.Cleanup(func() {
		_ = client.DeleteOrganizationScheduled(ctx, &lunogram.DeleteOrganizationScheduledRequest{
			Name: "contract_renewal",
			Identifier: []lunogram.ExternalID{
				{ExternalID: "scheduled_org_1"},
			},
		})
		_ = client.DeleteOrganization(ctx, &lunogram.DeleteOrganizationRequest{
			Identifier: []lunogram.ExternalID{
				{ExternalID: "scheduled_org_1"},
			},
		})
	})
}

func TestUpsertOrganizationScheduledRecurring(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()

	_, err := client.UpsertOrganization(ctx, &lunogram.UpsertOrganizationRequest{
		Identifier: []lunogram.ExternalID{
			{ExternalID: "recurring_org"},
		},
		Name: lunogram.String("Recurring Org"),
	})
	require.NoError(t, err, "UpsertOrganization should succeed")

	startAt := time.Now().Add(2 * time.Hour).UTC().Truncate(time.Second)

	accepted, err := client.UpsertOrganizationScheduled(ctx, &lunogram.UpsertOrganizationScheduledRequest{
		Name: "monthly_report",
		Identifier: []lunogram.ExternalID{
			{ExternalID: "recurring_org"},
		},
		StartAt:  &startAt,
		Interval: lunogram.String("720h"),
		Data: map[string]any{
			"report_type": "usage",
		},
	})
	require.NoError(t, err, "UpsertOrganizationScheduled (recurring) should succeed")
	assert.NotEmpty(t, accepted.ID)
	assert.Equal(t, "monthly_report", accepted.Name)

	t.Cleanup(func() {
		_ = client.DeleteOrganizationScheduled(ctx, &lunogram.DeleteOrganizationScheduledRequest{
			Name: "monthly_report",
			Identifier: []lunogram.ExternalID{
				{ExternalID: "recurring_org"},
			},
		})
		_ = client.DeleteOrganization(ctx, &lunogram.DeleteOrganizationRequest{
			Identifier: []lunogram.ExternalID{
				{ExternalID: "recurring_org"},
			},
		})
	})
}

func TestDeleteOrganizationScheduled(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()

	_, err := client.UpsertOrganization(ctx, &lunogram.UpsertOrganizationRequest{
		Identifier: []lunogram.ExternalID{
			{ExternalID: "delete_sched_org"},
		},
		Name: lunogram.String("Delete Sched Org"),
	})
	require.NoError(t, err, "UpsertOrganization should succeed")

	scheduledAt := time.Now().Add(48 * time.Hour).UTC().Truncate(time.Second)

	_, err = client.UpsertOrganizationScheduled(ctx, &lunogram.UpsertOrganizationScheduledRequest{
		Name: "to_be_deleted",
		Identifier: []lunogram.ExternalID{
			{ExternalID: "delete_sched_org"},
		},
		ScheduledAt: &scheduledAt,
	})
	require.NoError(t, err, "UpsertOrganizationScheduled should succeed")

	err = client.DeleteOrganizationScheduled(ctx, &lunogram.DeleteOrganizationScheduledRequest{
		Name: "to_be_deleted",
		Identifier: []lunogram.ExternalID{
			{ExternalID: "delete_sched_org"},
		},
	})
	require.NoError(t, err, "DeleteOrganizationScheduled should succeed")

	t.Cleanup(func() {
		_ = client.DeleteOrganization(ctx, &lunogram.DeleteOrganizationRequest{
			Identifier: []lunogram.ExternalID{
				{ExternalID: "delete_sched_org"},
			},
		})
	})
}
