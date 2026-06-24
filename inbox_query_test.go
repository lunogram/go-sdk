package lunogram

import (
	"testing"
)

// TestInboxQueryValues checks that the query encoder emits the exact parameter
// names the spec defines (source, external_id, channel, status, tags,
// message_source, priority, limit, offset) and joins tags with commas. These
// names must match the generated GetUserInboxParams/GetOrganizationInboxParams
// form tags; a mismatch would silently drop filters on the wire.
func TestInboxQueryValues(t *testing.T) {
	status := InboxStatusUnread
	source := "crm"
	priority := 4
	limit := 50
	offset := 10

	q := &InboxQuery{
		Source:        "default",
		ExternalID:    "user_123",
		Channel:       ChannelInbox,
		Status:        &status,
		Tags:          []string{"a", "b"},
		MessageSource: &source,
		Priority:      &priority,
		Limit:         &limit,
		Offset:        &offset,
	}

	got := q.values()
	want := map[string]string{
		"source":         "default",
		"external_id":    "user_123",
		"channel":        "inbox",
		"status":         "unread",
		"tags":           "a,b",
		"message_source": "crm",
		"priority":       "4",
		"limit":          "50",
		"offset":         "10",
	}
	for k, v := range want {
		if got.Get(k) != v {
			t.Errorf("values()[%q] = %q, want %q", k, got.Get(k), v)
		}
	}
	if len(got) != len(want) {
		t.Errorf("values() produced %d params, want %d: %v", len(got), len(want), got)
	}
}

// TestInboxQueryValuesOmitsOptional verifies that optional filters are omitted
// when unset, leaving only the three required parameters.
func TestInboxQueryValuesOmitsOptional(t *testing.T) {
	q := &InboxQuery{Source: "default", ExternalID: "user_123", Channel: ChannelInbox}
	got := q.values()
	if len(got) != 3 {
		t.Errorf("values() produced %d params, want 3: %v", len(got), got)
	}
}

// TestInboxCountQueryValues checks the count query encoder against the spec's
// required parameters (source, external_id, channel).
func TestInboxCountQueryValues(t *testing.T) {
	q := &InboxCountQuery{Source: "default", ExternalID: "user_123", Channel: ChannelInbox}
	got := q.values()
	want := map[string]string{"source": "default", "external_id": "user_123", "channel": "inbox"}
	for k, v := range want {
		if got.Get(k) != v {
			t.Errorf("values()[%q] = %q, want %q", k, got.Get(k), v)
		}
	}
	if len(got) != len(want) {
		t.Errorf("values() produced %d params, want %d: %v", len(got), len(want), got)
	}
}
