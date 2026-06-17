package mailchimp

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/sethvargo/go-envconfig"
)

type config struct {
	APIKey string `env:"MAILCHIMP_API_KEY"`

	ListID string `env:"MAILCHIMP_LIST_ID"`
}

// Client is the Mailchimp Marketing API client.
type Client struct {
	baseURL    string

	apiKey     string

	listID     string

	httpClient *http.Client
}

var (
	globalClient *Client

	clientOnce   sync.Once
)

// Init initialises the global Mailchimp client from environment variables.
// Returns an error if MAILCHIMP_API_KEY or MAILCHIMP_LIST_ID are missing or malformed.
func Init() error {
	var initErr error
	clientOnce.Do(func() {
		var cfg config
		if err := envconfig.Process(context.Background(), &cfg); err != nil {
			initErr = fmt.Errorf("processing mailchimp config: %w", err)
			return
		}

		if cfg.APIKey == "" || cfg.ListID == "" {
			initErr = fmt.Errorf("MAILCHIMP_API_KEY and MAILCHIMP_LIST_ID must both be set")
			return
		}

		dc, err := extractDataCenter(cfg.APIKey)
		if err != nil {
			initErr = fmt.Errorf("parsing mailchimp API key: %w", err)
			return
		}

		globalClient = &Client{
			baseURL: fmt.Sprintf("https://%s.api.mailchimp.com/3.0", dc),
			apiKey:  cfg.APIKey,
			listID:  cfg.ListID,
			httpClient: &http.Client{
				Timeout: 10 * time.Second,
			},
		}
	})
	return initErr
}

// IsConfigured returns true if the Mailchimp client has been initialised.
func IsConfigured() bool {
	return globalClient != nil
}

// extractDataCenter parses the data centre suffix from a Mailchimp API key.
// Mailchimp API keys have the format "key-us21" where "us21" is the data centre.
func extractDataCenter(apiKey string) (string, error) {
	idx := strings.LastIndex(apiKey, "-")
	if idx == -1 || idx == len(apiKey)-1 {
		return "", fmt.Errorf("API key missing data center suffix (expected format: key-us21)")
	}
	return apiKey[idx+1:], nil
}

// apiError represents a Mailchimp API error response.
type apiError struct {
	Type   string `json:"type"`

	Title  string `json:"title"`

	Status int    `json:"status"`

	Detail string `json:"detail"`
}

// do executes an authenticated request against the Mailchimp API.
func (c *Client) do(ctx context.Context, method, path string, body any) ([]byte, error) {
	var reqBody io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshalling request body: %w", err)
		}
		reqBody = strings.NewReader(string(data))
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reqBody)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	req.SetBasicAuth("anystring", c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("mailchimp %s %s: %w", method, path, err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	if resp.StatusCode >= 400 {
		var apiErr apiError
		if json.Unmarshal(respBody, &apiErr) == nil && apiErr.Detail != "" {
			return nil, fmt.Errorf("mailchimp %s %s: %d %s", method, path, apiErr.Status, apiErr.Detail)
		}
		return nil, fmt.Errorf("mailchimp %s %s: HTTP %d", method, path, resp.StatusCode)
	}

	return respBody, nil
}
