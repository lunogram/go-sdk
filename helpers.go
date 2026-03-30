package lunogram

// String returns a pointer to s. Use this to set optional string fields
// on request types.
//
//	client.UpsertUser(ctx, &lunogram.UpsertUserRequest{
//	    Identifier: []lunogram.ExternalID{{ExternalID: "user_1"}},
//	    Email:      lunogram.String("user@example.com"),
//	})
func String(s string) *string { return &s }
