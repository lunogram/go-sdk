package lunogram_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	lunogram "github.com/lunogram/go-sdk"
)

// testClient returns a configured Lunogram client for integration tests.
// It reads the API key and base URL from environment variables and skips
// the test when they are not set, so unit-test runs are not affected.
//
// Environment variables:
//
//	LUNOGRAM_API_KEY    – project-scoped API key (required)
//	LUNOGRAM_API_URL    – base URL of the Lunogram API, e.g. "https://lunogram.com" (required)
//	LUNOGRAM_PROJECT_ID – UUID of the key's project (optional; looked up from the key when unset)
func testClient(t *testing.T) *lunogram.Client {
	t.Helper()

	apiKey := os.Getenv("LUNOGRAM_API_KEY")
	urlEndpoint := os.Getenv("LUNOGRAM_API_URL")

	if apiKey == "" {
		t.Skip("LUNOGRAM_API_KEY is not set; skipping integration test")
	}
	if urlEndpoint == "" {
		t.Skip("LUNOGRAM_API_URL is not set; skipping integration test")
	}

	client, err := lunogram.NewClient(apiKey,
		lunogram.WithBaseURL(urlEndpoint),
		lunogram.WithProjectID(os.Getenv("LUNOGRAM_PROJECT_ID")),
	)
	require.NoError(t, err, "NewClient should succeed")

	return client
}
