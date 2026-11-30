package lunogram_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	lunogram "github.com/lunogram/go-sdk"
)

const testProjectID = "4c9d3163-7b64-4f9e-9068-d2e4b96be56b"

// fakeAPI serves the API-key lookup and records the paths of Client API calls.
type fakeAPI struct {
	lookups    atomic.Int32
	lookupFail atomic.Bool

	mu    sync.Mutex
	paths []string
}

func (f *fakeAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/api/admin/auth/key" {
		f.lookups.Add(1)
		if r.Header.Get("Authorization") != "Bearer sk_test" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if f.lookupFail.Load() {
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"title":"Forbidden","detail":"this endpoint is only available to api keys"}`))
			return
		}
		_, _ = w.Write([]byte(`{"id":"e3b0c442-98fc-4c14-9afb-f4c8996fb924","name":"key","project_id":"` + testProjectID + `","organization_id":"0f8fad5b-d9cb-469f-a165-70867728950e","role":"admin"}`))
		return
	}

	f.mu.Lock()
	f.paths = append(f.paths, r.URL.Path)
	f.mu.Unlock()
	w.WriteHeader(http.StatusAccepted)
}

func (f *fakeAPI) clientPaths() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.paths...)
}

func newFakeClient(t *testing.T, api *fakeAPI, opts ...lunogram.Option) *lunogram.Client {
	t.Helper()
	srv := httptest.NewServer(api)
	t.Cleanup(srv.Close)

	client, err := lunogram.NewClient("sk_test", append([]lunogram.Option{lunogram.WithBaseURL(srv.URL)}, opts...)...)
	require.NoError(t, err)
	return client
}

func TestProjectIsLookedUpOnceFromAPIKey(t *testing.T) {
	t.Parallel()

	api := &fakeAPI{}
	client := newFakeClient(t, api)
	ctx := context.Background()

	const calls = 16
	var wg sync.WaitGroup
	for range calls {
		wg.Add(1)
		go func() {
			defer wg.Done()
			assert.NoError(t, client.PostUserEvents(ctx, []lunogram.Event{{Name: "signed_up"}}))
		}()
	}
	wg.Wait()

	assert.Equal(t, int32(1), api.lookups.Load(), "concurrent first calls should share one lookup")
	paths := api.clientPaths()
	require.Len(t, paths, calls)
	for _, path := range paths {
		assert.Equal(t, "/api/client/projects/"+testProjectID+"/users/events", path)
	}

	projectID, err := client.ProjectID(ctx)
	require.NoError(t, err)
	assert.Equal(t, testProjectID, projectID)
	assert.Equal(t, int32(1), api.lookups.Load(), "the looked-up project should be cached")
}

func TestWithProjectIDSkipsLookup(t *testing.T) {
	t.Parallel()

	const explicit = "11111111-1111-4111-8111-111111111111"
	api := &fakeAPI{}
	client := newFakeClient(t, api, lunogram.WithProjectID(explicit))

	require.NoError(t, client.DeleteUser(context.Background(), &lunogram.DeleteUserRequest{}))

	assert.Zero(t, api.lookups.Load())
	assert.Equal(t, []string{"/api/client/projects/" + explicit + "/users"}, api.clientPaths())
}

func TestFailedProjectLookupIsRetried(t *testing.T) {
	t.Parallel()

	api := &fakeAPI{}
	api.lookupFail.Store(true)
	client := newFakeClient(t, api)
	ctx := context.Background()

	err := client.DeleteUser(ctx, &lunogram.DeleteUserRequest{})
	var apiErr *lunogram.APIError
	require.ErrorAs(t, err, &apiErr)
	assert.Equal(t, http.StatusForbidden, apiErr.StatusCode)
	assert.Empty(t, api.clientPaths(), "no Client API request without a project")

	api.lookupFail.Store(false)
	require.NoError(t, client.DeleteUser(ctx, &lunogram.DeleteUserRequest{}))
	assert.Equal(t, int32(2), api.lookups.Load())
	assert.Equal(t, []string{"/api/client/projects/" + testProjectID + "/users"}, api.clientPaths())
}

func TestNewClientRejectsInvalidProjectID(t *testing.T) {
	t.Parallel()

	_, err := lunogram.NewClient("sk_test", lunogram.WithProjectID("not-a-uuid"))
	require.Error(t, err)
}
