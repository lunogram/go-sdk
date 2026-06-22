// Package lunogram provides a Go client for the Lunogram Client API.
//
// Create a client with your API key and project ID, then use it to manage
// users, organizations, events, and scheduled resources in that project.
// Every Client API request is scoped to the project supplied at construction;
// the SDK injects the project into the request path automatically.
//
//	client, err := lunogram.NewClient("your-api-key", "your-project-id")
//	if err != nil {
//	    // handle invalid project ID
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
	"regexp"
	"time"
)

const (
	defaultBaseURL = "https://lunogram.com"
	defaultTimeout = 30 * time.Second
)

// uuidPattern matches a canonical RFC 4122 UUID (e.g. a project ID).
var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// Client communicates with the Lunogram Client API.
type Client struct {
	apiKey     string
	projectID  string
	baseURL    string
	httpClient *http.Client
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

// NewClient creates a Lunogram client authenticated with the given API key and
// scoped to the given project. projectID must be a non-empty UUID; every Client
// API request is issued under /api/client/projects/{projectID}/.
//
// It returns an error if projectID is empty or not a valid UUID.
func NewClient(apiKey, projectID string, opts ...Option) (*Client, error) {
	if projectID == "" {
		return nil, fmt.Errorf("lunogram: projectID is required")
	}
	if !uuidPattern.MatchString(projectID) {
		return nil, fmt.Errorf("lunogram: projectID %q is not a valid UUID", projectID)
	}

	c := &Client{
		apiKey:    apiKey,
		projectID: projectID,
		baseURL:   defaultBaseURL,
		httpClient: &http.Client{
			Timeout: defaultTimeout,
		},
	}
	for _, opt := range opts {
		opt(c)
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

// clientPath builds a fully-qualified Client API path for this client's
// project. path is the portion after the project segment and must begin with a
// slash (e.g. "/users", "/organizations/events"). The result is
// "/api/client/projects/{projectID}{path}".
func (c *Client) clientPath(path string) string {
	return "/api/client/projects/" + c.projectID + path
}

// do executes an HTTP request and decodes the JSON response into dst.
// If dst is nil the response body is discarded (used for 202/204 responses).
//
// path is relative to the project's Client API root (e.g. "/users"); the
// project segment is injected automatically via clientPath.
func (c *Client) do(ctx context.Context, method, path string, body any, dst any) error {
	var reqBody io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("lunogram: marshal request: %w", err)
		}
		reqBody = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+c.clientPath(path), reqBody)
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
