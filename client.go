// Package lunogram provides a Go client for the Lunogram Client API.
//
// Create a client with your API key, then use it to manage users,
// organizations, events, and scheduled resources in the key's project. Every
// Client API request is scoped to that project; the SDK looks the project up
// from the API key on first use and injects it into the request path.
//
//	client, err := lunogram.NewClient("your-api-key")
//	if err != nil {
//	    // handle invalid options
//	}
//	user, err := client.UpsertUser(ctx, &lunogram.UpsertUserRequest{...})
package lunogram

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/google/uuid"
)

const (
	defaultBaseURL = "https://lunogram.com"
	defaultTimeout = 30 * time.Second

	// currentAPIKeyPath is the management API endpoint through which an API
	// key looks up the project it is scoped to. It is not part of the vendored
	// Client API spec.
	currentAPIKeyPath = "/api/admin/auth/key"
)

// Client communicates with the Lunogram Client API.
type Client struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client

	// projectMu guards projectID. The write lock is held across the lookup
	// request so concurrent first calls share a single lookup.
	projectMu sync.RWMutex
	projectID string
}

// Option configures the Client.
type Option func(*Client)

// WithBaseURL overrides the default API base URL.
func WithBaseURL(url string) Option {
	return func(c *Client) {
		c.baseURL = url
	}
}

// WithHTTPClient sets a custom http.Client for requests.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) {
		c.httpClient = hc
	}
}

// WithTimeout sets the HTTP client timeout. Ignored if WithHTTPClient is also used.
func WithTimeout(d time.Duration) Option {
	return func(c *Client) {
		c.httpClient.Timeout = d
	}
}

// WithProjectID scopes the client to the given project (a UUID) instead of
// looking it up from the API key on first use. Set it to skip the lookup
// request, or when the credential is not an API key (e.g. a session token),
// since only API keys can look up their own project. An empty projectID is
// ignored.
func WithProjectID(projectID string) Option {
	return func(c *Client) {
		c.projectID = projectID
	}
}

// NewClient creates a Lunogram client authenticated with the given API key.
// Every Client API request is issued under
// /api/client/projects/{projectID}/, where the project is the one passed to
// WithProjectID or, without it, the project the API key belongs to.
//
// It returns an error if WithProjectID is given a value that is not a valid
// UUID.
func NewClient(apiKey string, opts ...Option) (*Client, error) {
	c := &Client{
		apiKey:  apiKey,
		baseURL: defaultBaseURL,
		httpClient: &http.Client{
			Timeout: defaultTimeout,
		},
	}
	for _, opt := range opts {
		opt(c)
	}
	if c.projectID != "" {
		if _, err := uuid.Parse(c.projectID); err != nil {
			return nil, fmt.Errorf("lunogram: projectID %q is not a valid UUID: %w", c.projectID, err)
		}
	}
	return c, nil
}

// APIError is returned when the API responds with a non-success status code.
type APIError struct {
	StatusCode int
	Title      string `json:"title"`
	Detail     string `json:"detail"`
}

func (e *APIError) Error() string {
	if e.Detail != "" {
		return fmt.Sprintf("lunogram: %s (%d): %s", e.Title, e.StatusCode, e.Detail)
	}
	return fmt.Sprintf("lunogram: %s (%d)", e.Title, e.StatusCode)
}

// ProjectID returns the project every Client API request is scoped to: the one
// passed to WithProjectID or, without it, the project the API key belongs to.
// The lookup runs once and its result is cached; a failed lookup is not cached,
// so the next call retries. Lookup failures wrap the underlying *APIError.
func (c *Client) ProjectID(ctx context.Context) (string, error) {
	c.projectMu.RLock()
	projectID := c.projectID
	c.projectMu.RUnlock()
	if projectID != "" {
		return projectID, nil
	}

	c.projectMu.Lock()
	defer c.projectMu.Unlock()
	if c.projectID != "" {
		return c.projectID, nil
	}

	var key struct {
		ProjectID string `json:"project_id"`
	}
	if err := c.send(ctx, http.MethodGet, currentAPIKeyPath, nil, &key); err != nil {
		return "", fmt.Errorf("lunogram: look up the API key's project (set WithProjectID to skip): %w", err)
	}
	if _, err := uuid.Parse(key.ProjectID); err != nil {
		return "", fmt.Errorf("lunogram: API key lookup returned invalid project ID %q: %w", key.ProjectID, err)
	}

	c.projectID = key.ProjectID
	return c.projectID, nil
}

// do executes a Client API request for the client's project and decodes the
// JSON response into dst. path is relative to the project's Client API root
// (e.g. "/users"); the request goes to
// "/api/client/projects/{projectID}{path}".
func (c *Client) do(ctx context.Context, method, path string, body any, dst any) error {
	projectID, err := c.ProjectID(ctx)
	if err != nil {
		return err
	}
	return c.send(ctx, method, "/api/client/projects/"+projectID+path, body, dst)
}

// send executes an HTTP request against path (relative to the base URL) and
// decodes the JSON response into dst. If dst is nil the response body is
// discarded (used for 202/204 responses).
func (c *Client) send(ctx context.Context, method, path string, body any, dst any) error {
	var reqBody io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("lunogram: marshal request: %w", err)
		}
		reqBody = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reqBody)
	if err != nil {
		return fmt.Errorf("lunogram: build request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("lunogram: send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		apiErr := &APIError{StatusCode: resp.StatusCode}
		if err := json.NewDecoder(resp.Body).Decode(apiErr); err != nil {
			return &APIError{
				StatusCode: resp.StatusCode,
				Title:      http.StatusText(resp.StatusCode),
			}
		}
		return apiErr
	}

	if dst != nil {
		if err := json.NewDecoder(resp.Body).Decode(dst); err != nil {
			return fmt.Errorf("lunogram: decode response: %w", err)
		}
	}

	return nil
}
