package lunogram

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/lunogram/go-sdk/gen"
)

// The SDK is layered: gen/ holds the spec-driven types generated from the
// vendored OpenAPI spec (spec/client.yaml), and the root package is a
// hand-written facade that keeps an ergonomic, stable public API on top of
// them. The facade types are not aliases of the generated types — they are
// hand-tuned for ergonomics (value strings/maps, the String helper) — so this
// test is the contract that keeps the two layers in lockstep with the spec.
//
// For each facade request/response type it marshals a populated value and
// unmarshals the JSON into the corresponding generated type (and back), failing
// if the wire shape diverges. Because the generated types are regenerated from
// the spec on every build (the CI drift check), a spec change that alters a
// field name, JSON tag, or type surfaces here as a failing test rather than as
// a silent wire-format mismatch at runtime.
//
// These tests run on every `go test` (they need no API credentials), unlike the
// integration tests in the *_test.go files which skip without a live backend.

// roundTrip marshals src (a facade value) to JSON, unmarshals it into dst (a
// pointer to the corresponding generated type), then marshals dst again and
// asserts the two encodings carry the same data. Object key order is ignored —
// oapi-codegen alphabetizes struct fields, which is not a wire difference — so
// the encodings are compared as decoded JSON values rather than as raw bytes.
//
// This proves the facade type and the generated type share the same JSON wire
// shape: same field set, same JSON tags, same value encodings.
func roundTrip(t *testing.T, name string, src, dst any) {
	t.Helper()

	srcJSON, err := json.Marshal(src)
	if err != nil {
		t.Fatalf("%s: marshal facade type: %v", name, err)
	}
	if err := json.Unmarshal(srcJSON, dst); err != nil {
		t.Fatalf("%s: unmarshal into generated type: %v", name, err)
	}
	dstJSON, err := json.Marshal(dst)
	if err != nil {
		t.Fatalf("%s: re-marshal generated type: %v", name, err)
	}
	if !jsonEqual(t, srcJSON, dstJSON) {
		t.Errorf("%s: wire shape drift between facade and generated type\n facade:    %s\n generated: %s",
			name, srcJSON, dstJSON)
	}
}

// jsonEqual reports whether two JSON encodings represent the same value,
// independent of object key ordering.
func jsonEqual(t *testing.T, a, b []byte) bool {
	t.Helper()
	if bytes.Equal(a, b) {
		return true
	}
	var av, bv any
	if err := json.Unmarshal(a, &av); err != nil {
		t.Fatalf("unmarshal a: %v", err)
	}
	if err := json.Unmarshal(b, &bv); err != nil {
		t.Fatalf("unmarshal b: %v", err)
	}
	return reflect.DeepEqual(av, bv)
}

func TestFacadeTypesConformToSpec(t *testing.T) {
	t.Parallel()

	at := time.Date(2025, 12, 25, 10, 0, 0, 0, time.UTC)

	t.Run("UpsertUserRequest", func(t *testing.T) {
		roundTrip(t, "UpsertUserRequest", &UpsertUserRequest{
			Identifier: []ExternalID{{Source: "default", ExternalID: "u1", Metadata: map[string]any{"k": "v"}}},
			Email:      String("u@example.com"),
			Phone:      String("+31612345678"),
			Timezone:   String("Europe/Amsterdam"),
			Locale:     String("nl-NL"),
			Data:       map[string]any{"plan": "pro"},
		}, &gen.IdentifyRequest{})
	})

	t.Run("DeleteUserRequest", func(t *testing.T) {
		roundTrip(t, "DeleteUserRequest", &DeleteUserRequest{
			Identifier: []ExternalID{{ExternalID: "u1"}},
		}, &gen.DeleteUserRequest{})
	})

	t.Run("Event", func(t *testing.T) {
		roundTrip(t, "Event", &Event{
			Name:       "purchase_completed",
			Identifier: []ExternalID{{ExternalID: "u1"}},
			Data:       map[string]any{"amount": 49.99},
		}, &gen.Event{})
	})

	t.Run("UpsertOrganizationRequest", func(t *testing.T) {
		roundTrip(t, "UpsertOrganizationRequest", &UpsertOrganizationRequest{
			Identifier: []ExternalID{{ExternalID: "o1"}},
			Name:       String("Acme Corp"),
			Data:       map[string]any{"industry": "tech"},
		}, &gen.OrganizationRequest{})
	})

	t.Run("DeleteOrganizationRequest", func(t *testing.T) {
		roundTrip(t, "DeleteOrganizationRequest", &DeleteOrganizationRequest{
			Identifier: []ExternalID{{ExternalID: "o1"}},
		}, &gen.DeleteOrganizationRequest{})
	})

	t.Run("OrganizationUserRequest", func(t *testing.T) {
		roundTrip(t, "OrganizationUserRequest", &OrganizationUserRequest{
			Organization: OrganizationRef{Identifier: []ExternalID{{ExternalID: "o1"}}},
			User:         UserRef{Identifier: []ExternalID{{ExternalID: "u1"}}},
			Data:         map[string]any{"role": "admin"},
		}, &gen.OrganizationUserRequest{})
	})

	t.Run("RemoveOrganizationUserRequest", func(t *testing.T) {
		roundTrip(t, "RemoveOrganizationUserRequest", &RemoveOrganizationUserRequest{
			Organization: OrganizationRef{Identifier: []ExternalID{{ExternalID: "o1"}}},
			User:         UserRef{Identifier: []ExternalID{{ExternalID: "u1"}}},
		}, &gen.RemoveOrganizationUserRequest{})
	})

	t.Run("OrganizationEvent", func(t *testing.T) {
		roundTrip(t, "OrganizationEvent", &OrganizationEvent{
			Name:       "subscription_upgraded",
			Identifier: []ExternalID{{ExternalID: "o1"}},
			Data:       map[string]any{"to_plan": "enterprise"},
		}, &gen.OrganizationEvent{})
	})

	t.Run("UpsertUserScheduledRequest", func(t *testing.T) {
		roundTrip(t, "UpsertUserScheduledRequest", &UpsertUserScheduledRequest{
			ID:          String("a1b2c3d4-e5f6-7890-abcd-ef1234567890"),
			Name:        "renewal_date",
			Identifier:  []ExternalID{{ExternalID: "u1"}},
			ScheduledAt: &at,
			Data:        map[string]any{"plan": "pro"},
		}, &gen.UpsertUserScheduledRequest{})
	})

	t.Run("DeleteUserScheduledRequest", func(t *testing.T) {
		roundTrip(t, "DeleteUserScheduledRequest", &DeleteUserScheduledRequest{
			ID:         String("a1b2c3d4-e5f6-7890-abcd-ef1234567890"),
			Identifier: []ExternalID{{ExternalID: "u1"}},
		}, &gen.DeleteUserScheduledRequest{})
	})

	t.Run("UpsertOrganizationScheduledRequest", func(t *testing.T) {
		roundTrip(t, "UpsertOrganizationScheduledRequest", &UpsertOrganizationScheduledRequest{
			Name:        "contract_renewal",
			Identifier:  []ExternalID{{ExternalID: "o1"}},
			ScheduledAt: &at,
			Data:        map[string]any{"seats": 100},
		}, &gen.UpsertOrganizationScheduledRequest{})
	})

	t.Run("DeleteOrganizationScheduledRequest", func(t *testing.T) {
		roundTrip(t, "DeleteOrganizationScheduledRequest", &DeleteOrganizationScheduledRequest{
			Name:       "contract_renewal",
			Identifier: []ExternalID{{ExternalID: "o1"}},
		}, &gen.DeleteOrganizationScheduledRequest{})
	})

	t.Run("ScheduledAccepted", func(t *testing.T) {
		roundTrip(t, "ScheduledAccepted", &ScheduledAccepted{
			ID:          "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
			Name:        "trial_end",
			ScheduledAt: at,
			Data:        map[string]any{"k": "v"},
		}, &gen.ScheduledAccepted{})
	})

	// Response types. The facade decodes API responses into these, so they must
	// match the generated shapes the server emits. The facade carries IDs as
	// strings where the generated types use openapi_types.UUID; a UUID marshals
	// to the same JSON string, so the wire shape is identical.
	t.Run("ExternalIDResponse", func(t *testing.T) {
		roundTrip(t, "ExternalIDResponse", &ExternalIDResponse{
			ID:         "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
			Source:     "default",
			ExternalID: "u1",
			Metadata:   map[string]any{"k": "v"},
			CreatedAt:  at,
			UpdatedAt:  at,
		}, &gen.ExternalIDResponse{})
	})

	t.Run("User", func(t *testing.T) {
		roundTrip(t, "User", &User{
			ID:        "9b1deb4d-3b7d-4bad-9bdd-2b0d7b3dcb6d",
			ProjectID: "4c9d3163-7b64-4f9e-9068-d2e4b96be56b",
			Identifier: []ExternalIDResponse{{
				ID: "a1b2c3d4-e5f6-7890-abcd-ef1234567890", Source: "default",
				ExternalID: "u1", CreatedAt: at, UpdatedAt: at,
			}},
			Email:         "u@example.com",
			Data:          map[string]any{"plan": "pro"},
			Timezone:      "Europe/Amsterdam",
			Locale:        "nl-NL",
			HasPushDevice: true,
			Version:       1,
			CreatedAt:     at,
			UpdatedAt:     at,
		}, &gen.User{})
	})

	t.Run("Organization", func(t *testing.T) {
		roundTrip(t, "Organization", &Organization{
			ID:        "9b1deb4d-3b7d-4bad-9bdd-2b0d7b3dcb6d",
			ProjectID: "4c9d3163-7b64-4f9e-9068-d2e4b96be56b",
			Identifier: []ExternalIDResponse{{
				ID: "a1b2c3d4-e5f6-7890-abcd-ef1234567890", Source: "default",
				ExternalID: "o1", CreatedAt: at, UpdatedAt: at,
			}},
			Name:      "Acme Corp",
			Data:      map[string]any{"industry": "tech"},
			Version:   1,
			CreatedAt: at,
			UpdatedAt: at,
		}, &gen.Organization{})
	})

	// Inbox request types. The facade carries UUID fields as strings; a UUID
	// marshals to the same JSON string, so the wire shape is identical.
	uuidStr := "a1b2c3d4-e5f6-7890-abcd-ef1234567890"
	priority := int16(4)

	t.Run("InboxMessageCreate", func(t *testing.T) {
		roundTrip(t, "InboxMessageCreate", &InboxMessageCreate{
			Target:           []ExternalID{{ExternalID: "u1"}},
			Identifier:       ExternalID{ExternalID: "msg_1"},
			Channel:          ChannelInbox,
			SenderIdentityID: String(uuidStr),
			CampaignID:       String(uuidStr),
			BroadcastID:      String(uuidStr),
			Content:          json.RawMessage(`{"title":"Hi"}`),
			Data:             map[string]any{"k": "v"},
			Tags:             []string{"welcome"},
			Priority:         &priority,
			Source:           String("crm"),
			ScheduledAt:      &at,
			ExpiresAt:        &at,
		}, &gen.InboxMessageCreate{})
	})

	t.Run("OrganizationInboxMessageCreate", func(t *testing.T) {
		roundTrip(t, "OrganizationInboxMessageCreate", &OrganizationInboxMessageCreate{
			Target:           []ExternalID{{ExternalID: "o1"}},
			Identifier:       ExternalID{ExternalID: "msg_1"},
			Channel:          ChannelInbox,
			SenderIdentityID: String(uuidStr),
			CampaignID:       String(uuidStr),
			BroadcastID:      String(uuidStr),
			Content:          json.RawMessage(`{"title":"Hi"}`),
			Data:             map[string]any{"k": "v"},
			Tags:             []string{"welcome"},
			Priority:         &priority,
			Source:           String("crm"),
			ScheduledAt:      &at,
			ExpiresAt:        &at,
		}, &gen.OrganizationInboxMessageCreate{})
	})

	t.Run("InboxMessageRef", func(t *testing.T) {
		roundTrip(t, "InboxMessageRef", &InboxMessageRef{
			Target:    []ExternalID{{ExternalID: "u1"}},
			MessageID: uuidStr,
		}, &gen.UserInboxMessageRef{})
	})

	t.Run("OrganizationInboxMessageRef", func(t *testing.T) {
		roundTrip(t, "OrganizationInboxMessageRef", &OrganizationInboxMessageRef{
			Target:    []ExternalID{{ExternalID: "o1"}},
			MessageID: uuidStr,
		}, &gen.OrganizationInboxMessageRef{})
	})

	// Inbox response types.
	t.Run("InboxMessage", func(t *testing.T) {
		roundTrip(t, "InboxMessage", &InboxMessage{
			ID:               uuidStr,
			ProjectID:        "4c9d3163-7b64-4f9e-9068-d2e4b96be56b",
			UserID:           String("9b1deb4d-3b7d-4bad-9bdd-2b0d7b3dcb6d"),
			ExternalID:       String("msg_1"),
			Channel:          ChannelInbox,
			SenderIdentityID: String(uuidStr),
			CampaignID:       String(uuidStr),
			BroadcastID:      String(uuidStr),
			Content:          json.RawMessage(`{"title":"Hi"}`),
			Data:             json.RawMessage(`{"k":"v"}`),
			Tags:             []string{"welcome"},
			Priority:         3,
			Source:           String("crm"),
			ScheduledAt:      at,
			ExpiresAt:        &at,
			ReadAt:           &at,
			ArchivedAt:       &at,
			SentAt:           &at,
			CreatedAt:        at,
			UpdatedAt:        at,
		}, &gen.InboxMessage{})
	})

	t.Run("InboxMessageList", func(t *testing.T) {
		roundTrip(t, "InboxMessageList", &InboxMessageList{
			Results: []InboxMessage{{
				ID:          uuidStr,
				ProjectID:   "4c9d3163-7b64-4f9e-9068-d2e4b96be56b",
				Channel:     ChannelInbox,
				Content:     json.RawMessage(`{}`),
				Data:        json.RawMessage(`{}`),
				Tags:        []string{},
				Priority:    3,
				ScheduledAt: at,
				CreatedAt:   at,
				UpdatedAt:   at,
			}},
			Total:  1,
			Limit:  20,
			Offset: 0,
		}, &gen.InboxMessageList{})
	})

	t.Run("InboxCount", func(t *testing.T) {
		roundTrip(t, "InboxCount", &InboxCount{
			Unread: 3,
			Total:  10,
		}, &gen.InboxCount{})
	})

	// Device, push and session types.
	t.Run("DeviceRegistration", func(t *testing.T) {
		os := DeviceOSWeb
		roundTrip(t, "DeviceRegistration", &DeviceRegistration{
			Identifier: []ExternalID{{ExternalID: "u1"}},
			DeviceID:   "device_1",
			Config: DeviceConfig{
				Token:          String("fcm-token"),
				Endpoint:       String("https://push.example.com/sub"),
				ExpirationTime: &at,
				Keys:           &DeviceKeys{P256dh: "p256", Auth: "auth"},
			},
			OS:         &os,
			OSVersion:  String("17.0"),
			Model:      String("Pixel"),
			AppVersion: String("1.2.3"),
			Data:       json.RawMessage(`{"channel":"beta"}`),
		}, &gen.DeviceRegistration{})
	})

	t.Run("VapidPublicKey", func(t *testing.T) {
		roundTrip(t, "VapidPublicKey", &VapidPublicKey{
			PublicKey: "BPublicKeyValue",
		}, &gen.VapidPublicKey{})
	})

	t.Run("CreateSessionRequest", func(t *testing.T) {
		roundTrip(t, "CreateSessionRequest", &CreateSessionRequest{
			UserID: "user_12345",
		}, &gen.CreateSession{})
	})

	t.Run("SessionToken", func(t *testing.T) {
		roundTrip(t, "SessionToken", &SessionToken{
			Token:     "signed.session.token",
			ExpiresAt: at,
		}, &gen.SessionToken{})
	})
}
