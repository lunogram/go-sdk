package lunogram

import "time"

// ExternalID identifies a user or organization by an external system identifier.
type ExternalID struct {
	// Source of the identifier (e.g. "default", "anonymous", or a custom source).
	// Defaults to "default" if empty.
	Source string `json:"source,omitempty"`

	// ExternalID is the identifier value in the external system.
	ExternalID string `json:"external_id"`

	// Metadata is optional key-value data associated with this identifier.
	Metadata map[string]any `json:"metadata,omitempty"`
}

// ExternalIDResponse is an external identifier as returned in API responses.
type ExternalIDResponse struct {
	ID         string         `json:"id"`
	Source     string         `json:"source"`
	ExternalID string         `json:"external_id"`
	Metadata   map[string]any `json:"metadata,omitempty"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
}

// User represents a user profile in Lunogram.
type User struct {
	ID            string               `json:"id"`
	ProjectID     string               `json:"project_id"`
	Identifier    []ExternalIDResponse `json:"identifier"`
	Email         string               `json:"email,omitempty"`
	Phone         string               `json:"phone,omitempty"`
	Data          map[string]any       `json:"data"`
	Timezone      string               `json:"timezone,omitempty"`
	Locale        string               `json:"locale,omitempty"`
	HasPushDevice bool                 `json:"has_push_device"`
	Version       int32                `json:"version"`
	CreatedAt     time.Time            `json:"created_at"`
	UpdatedAt     time.Time            `json:"updated_at"`
}

// Organization represents an organization in Lunogram.
type Organization struct {
	ID         string               `json:"id"`
	ProjectID  string               `json:"project_id"`
	Identifier []ExternalIDResponse `json:"identifier"`
	Name       string               `json:"name,omitempty"`
	Data       map[string]any       `json:"data"`
	Version    int32                `json:"version"`
	CreatedAt  time.Time            `json:"created_at"`
	UpdatedAt  time.Time            `json:"updated_at"`
}

// UpsertUserRequest creates or updates a user profile.
type UpsertUserRequest struct {
	// Identifier contains one or more external identifiers for the user.
	Identifier []ExternalID `json:"identifier"`

	// Email address of the user.
	Email *string `json:"email,omitempty"`

	// Phone number in E.164 format (e.g. "+31612345678").
	Phone *string `json:"phone,omitempty"`

	// Timezone in IANA format (e.g. "Europe/Amsterdam").
	Timezone *string `json:"timezone,omitempty"`

	// Locale as a BCP 47 tag (e.g. "nl-NL").
	Locale *string `json:"locale,omitempty"`

	// Data holds arbitrary user attributes.
	Data map[string]any `json:"data,omitempty"`
}

// DeleteUserRequest deletes a user by identifier.
type DeleteUserRequest struct {
	Identifier []ExternalID `json:"identifier"`
}

// Event represents a user event to be ingested.
type Event struct {
	// Name of the event (e.g. "purchase_completed").
	Name string `json:"name"`

	// Identifier targets a specific user. Mutually exclusive with Match.
	Identifier []ExternalID `json:"identifier,omitempty"`

	// Match is a JSONB containment filter to target users by data attributes.
	// Mutually exclusive with Identifier.
	Match map[string]any `json:"match,omitempty"`

	// Data holds event-specific attributes.
	Data map[string]any `json:"data"`
}

// Channel identifies the delivery channel for inbox messages.
type Channel string

// InboxStatus filters inbox messages by status.
type InboxStatus string

const (
	InboxStatusUnread   InboxStatus = "unread"
	InboxStatusOpened   InboxStatus = "opened"
	InboxStatusArchived InboxStatus = "archived"
)

// UserInboxQuery holds filters for querying user inbox messages.
type UserInboxQuery struct {
	Source        string
	ExternalID    string
	Status        *InboxStatus
	Tags          []string
	MessageSource *string
	Priority      *int
	Channel       Channel
	Limit         *int
	Offset        *int
}

// PostUserInboxMessagesRequest is the payload for creating user inbox messages.
type PostUserInboxMessagesRequest struct {
	Source     string           `json:"source"`
	ExternalID string           `json:"external_id"`
	Messages   []map[string]any `json:"messages"`
}

// UserInboxMessageEvents is the payload for marking user inbox messages as opened or archived.
type UserInboxMessageEvents struct {
	Source     string   `json:"source"`
	ExternalID string   `json:"external_id"`
	MessageIDs []string `json:"message_ids"`
}

// InboxMessage is a single inbox message as returned by the API.
type InboxMessage struct {
	ID        string         `json:"id"`
	Data      map[string]any `json:"data"`
	Status    InboxStatus    `json:"status"`
	Channel   Channel        `json:"channel"`
	Priority  int            `json:"priority"`
	Tags      []string       `json:"tags"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

// InboxMessageList is the response payload for inbox message queries.
type InboxMessageList struct {
	Data  []InboxMessage `json:"data"`
	Total int            `json:"total"`
}

// InboxCount is the response payload for inbox count queries.
type InboxCount struct {
	Unread int `json:"unread"`
	Total  int `json:"total"`
}

// OrganizationInboxQuery holds filters for querying organization inbox messages.
type OrganizationInboxQuery struct {
	Source        string
	ExternalID    string
	Status        *InboxStatus
	Tags          []string
	MessageSource *string
	Priority      *int
	Channel       Channel
	Limit         *int
	Offset        *int
}

// PostOrganizationInboxMessagesRequest is the payload for creating organization inbox messages.
type PostOrganizationInboxMessagesRequest struct {
	Source     string           `json:"source"`
	ExternalID string           `json:"external_id"`
	Messages   []map[string]any `json:"messages"`
}

// OrganizationInboxMessageEvents is the payload for marking organization inbox messages as opened or archived.
type OrganizationInboxMessageEvents struct {
	Source     string   `json:"source"`
	ExternalID string   `json:"external_id"`
	MessageIDs []string `json:"message_ids"`
}

// UpsertOrganizationRequest creates or updates an organization.
type UpsertOrganizationRequest struct {
	Identifier []ExternalID   `json:"identifier"`
	Name       *string        `json:"name,omitempty"`
	Data       map[string]any `json:"data,omitempty"`
}

// DeleteOrganizationRequest deletes an organization by identifier.
type DeleteOrganizationRequest struct {
	Identifier []ExternalID `json:"identifier"`
}

// OrganizationUserRequest adds a user to an organization.
type OrganizationUserRequest struct {
	Organization OrganizationRef `json:"organization"`
	User         UserRef         `json:"user"`

	// Data holds organization-specific attributes for this user (e.g. role, department).
	Data map[string]any `json:"data,omitempty"`
}

// RemoveOrganizationUserRequest removes a user from an organization.
type RemoveOrganizationUserRequest struct {
	Organization OrganizationRef `json:"organization"`
	User         UserRef         `json:"user"`
}

// OrganizationRef identifies an organization by its external identifiers.
type OrganizationRef struct {
	Identifier []ExternalID `json:"identifier"`
}

// UserRef identifies a user by its external identifiers.
type UserRef struct {
	Identifier []ExternalID `json:"identifier"`
}

// OrganizationEvent represents an organization event to be ingested.
type OrganizationEvent struct {
	// Name of the event (e.g. "subscription_upgraded").
	Name string `json:"name"`

	// Identifier targets a specific organization. Mutually exclusive with Match.
	Identifier []ExternalID `json:"identifier,omitempty"`

	// Match is a JSONB containment filter to target organizations by data attributes.
	// Mutually exclusive with Identifier.
	Match map[string]any `json:"match,omitempty"`

	// Data holds event-specific attributes.
	Data map[string]any `json:"data,omitempty"`
}

// UpsertUserScheduledRequest creates or updates a scheduled resource for a user.
type UpsertUserScheduledRequest struct {
	// Name of the scheduled resource (e.g. "renewal_date").
	Name string `json:"name"`

	// Identifier targets a specific user.
	Identifier []ExternalID `json:"identifier,omitempty"`

	// ScheduledAt is the trigger time for single schedules.
	ScheduledAt *time.Time `json:"scheduled_at,omitempty"`

	// StartAt is the start time for recurring schedules. Defaults to now if omitted.
	StartAt *time.Time `json:"start_at,omitempty"`

	// Interval for recurring schedules (e.g. "24h"). When set, the schedule becomes recurring.
	Interval *string `json:"interval,omitempty"`

	// Data holds scheduled resource attributes.
	Data map[string]any `json:"data,omitempty"`
}

// DeleteUserScheduledRequest deletes all scheduled instances for a user with the given name.
type DeleteUserScheduledRequest struct {
	// Name of the scheduled resource to delete.
	Name string `json:"name"`

	// Identifier targets a specific user.
	Identifier []ExternalID `json:"identifier,omitempty"`
}

// UpsertOrganizationScheduledRequest creates or updates a scheduled resource for an organization.
type UpsertOrganizationScheduledRequest struct {
	// Name of the scheduled resource (e.g. "contract_renewal").
	Name string `json:"name"`

	// Identifier targets a specific organization.
	Identifier []ExternalID `json:"identifier"`

	// ScheduledAt is the trigger time for single schedules.
	ScheduledAt *time.Time `json:"scheduled_at,omitempty"`

	// StartAt is the start time for recurring schedules. Defaults to now if omitted.
	StartAt *time.Time `json:"start_at,omitempty"`

	// Interval for recurring schedules (e.g. "24h"). When set, the schedule becomes recurring.
	Interval *string `json:"interval,omitempty"`

	// Data holds scheduled resource attributes.
	Data map[string]any `json:"data,omitempty"`
}

// DeleteOrganizationScheduledRequest deletes all scheduled instances for an organization with the given name.
type DeleteOrganizationScheduledRequest struct {
	// Name of the scheduled resource to delete.
	Name string `json:"name"`

	// Identifier targets a specific organization.
	Identifier []ExternalID `json:"identifier"`
}

// ScheduledAccepted is returned when a scheduled resource is accepted for processing.
type ScheduledAccepted struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	ScheduledAt time.Time      `json:"scheduled_at"`
	Data        map[string]any `json:"data,omitempty"`
}
