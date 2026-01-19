package truss

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestNewClient(t *testing.T) {
	t.Run("with API key option", func(t *testing.T) {
		client := NewClient(WithAPIKey("test-key"))
		if client.apiKey != "test-key" {
			t.Errorf("expected apiKey 'test-key', got %q", client.apiKey)
		}
		if client.baseURL != DefaultBaseURL {
			t.Errorf("expected baseURL %q, got %q", DefaultBaseURL, client.baseURL)
		}
	})

	t.Run("with custom base URL", func(t *testing.T) {
		client := NewClient(
			WithAPIKey("key"),
			WithBaseURL("https://custom.example.com"),
		)
		if client.baseURL != "https://custom.example.com" {
			t.Errorf("expected custom baseURL, got %q", client.baseURL)
		}
	})

	t.Run("from environment variable", func(t *testing.T) {
		os.Setenv("BASETEN_API_KEY", "env-key")
		defer os.Unsetenv("BASETEN_API_KEY")

		client := NewClient()
		if client.apiKey != "env-key" {
			t.Errorf("expected apiKey from env, got %q", client.apiKey)
		}
	})

	t.Run("option overrides environment", func(t *testing.T) {
		os.Setenv("BASETEN_API_KEY", "env-key")
		defer os.Unsetenv("BASETEN_API_KEY")

		client := NewClient(WithAPIKey("option-key"))
		if client.apiKey != "option-key" {
			t.Errorf("expected option to override env, got %q", client.apiKey)
		}
	})
}

func TestNewClientFromConfig(t *testing.T) {
	// This test would require mocking the home directory
	// For now, we test that it returns an error for nonexistent config
	_, err := NewClientFromConfig("nonexistent-remote")
	if err == nil {
		t.Error("expected error for nonexistent config")
	}
}

func TestClientWhoAmI(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/graphql/" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Api-Key test-key" {
			t.Errorf("unexpected auth header: %s", r.Header.Get("Authorization"))
		}

		response := map[string]any{
			"data": map[string]any{
				"organization": map[string]any{
					"workspace_name": "test-workspace",
				},
				"user": map[string]any{
					"email": "test@example.com",
				},
			},
		}
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	client := NewClient(
		WithAPIKey("test-key"),
		WithBaseURL(server.URL),
	)

	user, err := client.WhoAmI(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if user.Email != "test@example.com" {
		t.Errorf("expected email 'test@example.com', got %q", user.Email)
	}
	if user.WorkspaceName != "test-workspace" {
		t.Errorf("expected workspace 'test-workspace', got %q", user.WorkspaceName)
	}
}

func TestClientWhoAmINoAPIKey(t *testing.T) {
	client := NewClient()
	_, err := client.WhoAmI(context.Background())
	if err == nil {
		t.Error("expected error when no API key configured")
	}
	if _, ok := err.(*AuthError); !ok {
		t.Errorf("expected AuthError, got %T", err)
	}
}

func TestClientPushNoAPIKey(t *testing.T) {
	client := NewClient()
	_, err := client.Push(context.Background(), ".", "model")
	if err == nil {
		t.Error("expected error when no API key configured")
	}
	if _, ok := err.(*AuthError); !ok {
		t.Errorf("expected AuthError, got %T", err)
	}
}

func TestClientTeams(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := map[string]any{
			"data": map[string]any{
				"teams": []map[string]any{
					{"id": "team-1", "name": "ML Team"},
					{"id": "team-2", "name": "Data Team"},
				},
			},
		}
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	client := NewClient(
		WithAPIKey("test-key"),
		WithBaseURL(server.URL),
	)

	teams, err := client.Teams(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(teams) != 2 {
		t.Errorf("expected 2 teams, got %d", len(teams))
	}
	if teams[0].Name != "ML Team" {
		t.Errorf("expected first team 'ML Team', got %q", teams[0].Name)
	}
}

func TestClientModels(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := map[string]any{
			"data": map[string]any{
				"models": []map[string]any{
					{
						"id":   "model-1",
						"name": "my-model",
						"team": map[string]any{
							"id":   "team-1",
							"name": "ML Team",
						},
						"versions": []map[string]any{
							{
								"id":                        "v1",
								"semver":                    "1.0.0",
								"current_deployment_status": "ACTIVE",
								"is_primary":                true,
							},
						},
					},
				},
			},
		}
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	client := NewClient(
		WithAPIKey("test-key"),
		WithBaseURL(server.URL),
	)

	models, err := client.Models(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(models) != 1 {
		t.Fatalf("expected 1 model, got %d", len(models))
	}

	model := models[0]
	if model.Name != "my-model" {
		t.Errorf("expected name 'my-model', got %q", model.Name)
	}
	if model.Team == nil || model.Team.Name != "ML Team" {
		t.Error("expected team to be set")
	}
	if len(model.Versions) != 1 {
		t.Errorf("expected 1 version, got %d", len(model.Versions))
	}
	if model.Versions[0].DeploymentStatus != StatusActive {
		t.Errorf("expected ACTIVE status, got %s", model.Versions[0].DeploymentStatus)
	}
}

func TestPushResult(t *testing.T) {
	t.Run("predict URL for draft", func(t *testing.T) {
		result := &PushResult{
			Hostname: "https://model-abc.api.baseten.co",
			IsDraft:  true,
		}
		url := result.PredictURL()
		expected := "https://model-abc.api.baseten.co/development/predict"
		if url != expected {
			t.Errorf("expected %q, got %q", expected, url)
		}
	})

	t.Run("predict URL for production", func(t *testing.T) {
		result := &PushResult{
			Hostname: "https://model-abc.api.baseten.co",
			IsDraft:  false,
		}
		url := result.PredictURL()
		expected := "https://model-abc.api.baseten.co/production/predict"
		if url != expected {
			t.Errorf("expected %q, got %q", expected, url)
		}
	})

	t.Run("logs URL for draft", func(t *testing.T) {
		result := &PushResult{
			ModelID:   "model-123",
			VersionID: "v-456",
			IsDraft:   true,
		}
		url := result.LogsURL("")
		expected := "https://app.baseten.co/models/model-123/development/logs"
		if url != expected {
			t.Errorf("expected %q, got %q", expected, url)
		}
	})

	t.Run("logs URL for production", func(t *testing.T) {
		result := &PushResult{
			ModelID:   "model-123",
			VersionID: "v-456",
			IsDraft:   false,
		}
		url := result.LogsURL("https://custom.baseten.co")
		expected := "https://custom.baseten.co/models/model-123/versions/v-456/logs"
		if url != expected {
			t.Errorf("expected %q, got %q", expected, url)
		}
	})
}

func TestPushOptions(t *testing.T) {
	t.Run("publish sets publish flag", func(t *testing.T) {
		opts := &pushOptions{}
		Publish()(opts)
		if !opts.publish {
			t.Error("expected publish to be true")
		}
	})

	t.Run("promote sets both flags", func(t *testing.T) {
		opts := &pushOptions{}
		Promote()(opts)
		if !opts.promote {
			t.Error("expected promote to be true")
		}
		if !opts.publish {
			t.Error("expected publish to be true when promoting")
		}
	})

	t.Run("environment sets publish", func(t *testing.T) {
		opts := &pushOptions{}
		WithEnvironment("staging")(opts)
		if opts.environment != "staging" {
			t.Errorf("expected environment 'staging', got %q", opts.environment)
		}
		if !opts.publish {
			t.Error("expected publish to be true when environment is set")
		}
	})

	t.Run("team name", func(t *testing.T) {
		opts := &pushOptions{}
		WithTeam("ml-team")(opts)
		if opts.teamName != "ml-team" {
			t.Errorf("expected team 'ml-team', got %q", opts.teamName)
		}
	})
}

func TestClientValidate(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := map[string]any{
			"data": map[string]any{
				"truss_validation": map[string]any{
					"success": true,
					"details": []string{},
				},
			},
		}
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")
	if err := os.WriteFile(configPath, []byte("model_name: test"), 0644); err != nil {
		t.Fatal(err)
	}

	client := NewClient(
		WithAPIKey("test-key"),
		WithBaseURL(server.URL),
	)

	result, err := client.Validate(context.Background(), tmpDir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !result.Success {
		t.Error("expected validation to succeed")
	}
}
