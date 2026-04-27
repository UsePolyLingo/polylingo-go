package polylingo

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

// Options configures the PolyLingo client.
type Options struct {
	// APIKey is required (Bearer token).
	APIKey string
	// BaseURL is optional; default is https://api.usepolylingo.com/v1
	BaseURL string
	// Timeout is the per-request timeout for the HTTP client. Zero means 120s.
	Timeout time.Duration
}

// Client is the PolyLingo API client.
type Client struct {
	api  *apiClient
	Jobs *JobsClient
}

// New builds a Client. Returns an error if APIKey is empty.
func New(opts Options) (*Client, error) {
	if opts.APIKey == "" {
		return nil, fmt.Errorf("polylingo: APIKey is required")
	}
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = 120 * time.Second
	}
	api := newAPIClient(opts.APIKey, opts.BaseURL, timeout)
	return &Client{
		api:  api,
		Jobs: &JobsClient{api: api},
	}, nil
}

// Health calls GET /health.
func (c *Client) Health(ctx context.Context) (*HealthResponse, error) {
	var out HealthResponse
	err := c.api.doJSON(ctx, http.MethodGet, "/health", nil, http.StatusOK, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// Languages calls GET /languages.
func (c *Client) Languages(ctx context.Context) (*LanguagesResponse, error) {
	var out LanguagesResponse
	err := c.api.doJSON(ctx, http.MethodGet, "/languages", nil, http.StatusOK, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// Usage calls GET /usage.
func (c *Client) Usage(ctx context.Context) (*UsageResponse, error) {
	var out UsageResponse
	err := c.api.doJSON(ctx, http.MethodGet, "/usage", nil, http.StatusOK, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// Translate calls POST /translate.
func (c *Client) Translate(ctx context.Context, p TranslateParams) (*TranslateResult, error) {
	var out TranslateResult
	err := c.api.doJSON(ctx, http.MethodPost, "/translate", p, http.StatusOK, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// Batch calls POST /translate/batch.
func (c *Client) Batch(ctx context.Context, p BatchParams) (*BatchResult, error) {
	var out BatchResult
	err := c.api.doJSON(ctx, http.MethodPost, "/translate/batch", p, http.StatusOK, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}
