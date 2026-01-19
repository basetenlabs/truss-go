// Package truss provides a Go SDK for deploying models to Baseten using Truss.
package truss

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// Client is the main entry point for interacting with the Baseten API.
type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
	api        *graphqlClient
}

// ClientOption configures a Client.
type ClientOption func(*Client)

// WithAPIKey sets the API key for authentication.
func WithAPIKey(key string) ClientOption {
	return func(c *Client) {
		c.apiKey = key
	}
}

// WithBaseURL sets the base URL for the Baseten API.
func WithBaseURL(url string) ClientOption {
	return func(c *Client) {
		c.baseURL = url
	}
}

// WithHTTPClient sets a custom HTTP client.
func WithHTTPClient(client *http.Client) ClientOption {
	return func(c *Client) {
		c.httpClient = client
	}
}

// NewClient creates a new Truss client.
// If no API key is provided via options, it attempts to read from BASETEN_API_KEY env var.
func NewClient(opts ...ClientOption) *Client {
	c := &Client{
		baseURL: DefaultBaseURL,
		httpClient: &http.Client{
			Timeout: DefaultTimeout,
		},
	}

	for _, opt := range opts {
		opt(c)
	}

	if c.apiKey == "" {
		c.apiKey = os.Getenv("BASETEN_API_KEY")
	}

	c.api = &graphqlClient{
		baseURL:    c.baseURL,
		apiKey:     c.apiKey,
		httpClient: c.httpClient,
	}

	return c
}

// NewClientFromConfig creates a client using configuration from ~/.trussrc.
func NewClientFromConfig(remoteName string) (*Client, error) {
	cfg, err := LoadConfig(remoteName)
	if err != nil {
		return nil, err
	}

	return NewClient(
		WithAPIKey(cfg.APIKey),
		WithBaseURL(cfg.BaseURL),
	), nil
}

// Push deploys a truss to Baseten.
func (c *Client) Push(ctx context.Context, trussDir, modelName string, opts ...PushOption) (*PushResult, error) {
	if c.apiKey == "" {
		return nil, &AuthError{Message: "no API key configured"}
	}
	return c.push(ctx, trussDir, modelName, opts...)
}

// WhoAmI returns information about the authenticated user.
func (c *Client) WhoAmI(ctx context.Context) (*User, error) {
	if c.apiKey == "" {
		return nil, &AuthError{Message: "no API key configured"}
	}
	return c.api.whoAmI(ctx)
}

// Models returns all models accessible to the authenticated user.
func (c *Client) Models(ctx context.Context, opts ...ModelsOption) ([]Model, error) {
	if c.apiKey == "" {
		return nil, &AuthError{Message: "no API key configured"}
	}

	options := &modelsOptions{}
	for _, opt := range opts {
		opt(options)
	}

	return c.api.getModels(ctx, options.teamID)
}

// ModelsOption configures the Models query.
type ModelsOption func(*modelsOptions)

type modelsOptions struct {
	teamID string
}

// WithTeamFilter filters models to only those owned by the specified team.
func WithTeamFilter(teamName string) ModelsOption {
	return func(o *modelsOptions) {
		// Note: This sets the team name, but we'd need to resolve it to ID.
		// For simplicity, the caller should use team ID directly or we resolve it.
		o.teamID = teamName
	}
}

// Teams returns all teams accessible to the authenticated user.
func (c *Client) Teams(ctx context.Context) ([]Team, error) {
	if c.apiKey == "" {
		return nil, &AuthError{Message: "no API key configured"}
	}
	return c.api.getTeams(ctx)
}

// Validate checks if a truss configuration is valid without deploying.
func (c *Client) Validate(ctx context.Context, trussDir string) (*ValidationResult, error) {
	if c.apiKey == "" {
		return nil, &AuthError{Message: "no API key configured"}
	}

	configPath := trussDir + "/config.yaml"
	configBytes, err := os.ReadFile(configPath)
	if err != nil {
		return nil, &ConfigError{Message: "failed to read config.yaml", Cause: err}
	}

	// Parse YAML and convert to JSON for the API
	var configData map[string]any
	if err := yaml.Unmarshal(configBytes, &configData); err != nil {
		return nil, &ConfigError{Message: "failed to parse config.yaml", Cause: err}
	}

	configJSON, err := json.Marshal(configData)
	if err != nil {
		return nil, &ConfigError{Message: "failed to convert config to JSON", Cause: err}
	}

	encoded := base64.StdEncoding.EncodeToString(configJSON)
	return c.api.validateConfig(ctx, encoded, "")
}

// BaseURL returns the configured base URL.
func (c *Client) BaseURL() string {
	return c.baseURL
}

// SetTimeout sets the HTTP client timeout.
func (c *Client) SetTimeout(d time.Duration) {
	c.httpClient.Timeout = d
}
