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
// Required environment variables:
//
//	LUNOGRAM_API_KEY    – project-scoped API key
//	LUNOGRAM_PROJECT_ID – UUID of the Lunogram project to operate on
//	LUNOGRAM_API_URL    – base URL of the Lunogram API (e.g. "https://lunogram.com")
func testClient(t *testing.T) *lunogram.Client {
	t.Helper()

	apiKey := os.Getenv("LUNOGRAM_API_KEY")
	projectID := os.Getenv("LUNOGRAM_PROJECT_ID")
	urlEndpoint := os.Getenv("LUNOGRAM_API_URL")

	if apiKey == "" {
		t.Skip("LUNOGRAM_API_KEY is not set; skipping integration test")
	}
	if projectID == "" {
		t.Skip("LUNOGRAM_PROJECT_ID is not set; skipping integration test")
	}
	if urlEndpoint == "" {
		t.Skip("LUNOGRAM_API_URL is not set; skipping integration test")
	}

	require.NotEmpty(t, apiKey, "LUNOGRAM_API_KEY must not be empty")
	require.NotEmpty(t, projectID, "LUNOGRAM_PROJECT_ID must not be empty")
	require.NotEmpty(t, urlEndpoint, "LUNOGRAM_API_URL must not be empty")

	client, err := lunogram.NewClient(apiKey, projectID, lunogram.WithBaseURL(urlEndpoint))
	require.NoError(t, err, "NewClient should succeed")

	return client
}
