package truss

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfigFromPath(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, ".trussrc")

	content := `[baseten]
remote_provider = baseten
api_key = test-api-key-123
remote_url = https://app.baseten.co

[staging]
remote_provider = baseten
api_key = staging-key-456
remote_url = https://staging.baseten.co
`
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	t.Run("load baseten remote", func(t *testing.T) {
		cfg, err := LoadConfigFromPath(configPath, "baseten")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if cfg.Name != "baseten" {
			t.Errorf("expected name 'baseten', got %q", cfg.Name)
		}
		if cfg.APIKey != "test-api-key-123" {
			t.Errorf("expected api_key 'test-api-key-123', got %q", cfg.APIKey)
		}
		if cfg.BaseURL != "https://app.baseten.co" {
			t.Errorf("expected remote_url 'https://app.baseten.co', got %q", cfg.BaseURL)
		}
		if cfg.Provider != "baseten" {
			t.Errorf("expected provider 'baseten', got %q", cfg.Provider)
		}
	})

	t.Run("load staging remote", func(t *testing.T) {
		cfg, err := LoadConfigFromPath(configPath, "staging")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if cfg.APIKey != "staging-key-456" {
			t.Errorf("expected api_key 'staging-key-456', got %q", cfg.APIKey)
		}
		if cfg.BaseURL != "https://staging.baseten.co" {
			t.Errorf("expected remote_url 'https://staging.baseten.co', got %q", cfg.BaseURL)
		}
	})

	t.Run("remote not found", func(t *testing.T) {
		_, err := LoadConfigFromPath(configPath, "nonexistent")
		if err == nil {
			t.Fatal("expected error for nonexistent remote")
		}
		if _, ok := err.(*ConfigError); !ok {
			t.Errorf("expected ConfigError, got %T", err)
		}
	})

	t.Run("file not found", func(t *testing.T) {
		_, err := LoadConfigFromPath("/nonexistent/path/.trussrc", "baseten")
		if err == nil {
			t.Fatal("expected error for nonexistent file")
		}
	})
}

func TestLoadConfigDefaultURL(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, ".trussrc")

	content := `[minimal]
api_key = my-key
`
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadConfigFromPath(configPath, "minimal")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.BaseURL != DefaultBaseURL {
		t.Errorf("expected default URL %q, got %q", DefaultBaseURL, cfg.BaseURL)
	}
}

func TestLoadConfigMissingAPIKey(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, ".trussrc")

	content := `[nokey]
remote_url = https://example.com
`
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	_, err := LoadConfigFromPath(configPath, "nokey")
	if err == nil {
		t.Fatal("expected error for missing api_key")
	}
}

func TestListRemotesFromPath(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, ".trussrc")

	content := `[baseten]
api_key = key1

[staging]
api_key = key2

[production]
api_key = key3
`
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	remotes, err := ListRemotesFromPath(configPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(remotes) != 3 {
		t.Errorf("expected 3 remotes, got %d", len(remotes))
	}

	expected := map[string]bool{"baseten": true, "staging": true, "production": true}
	for _, r := range remotes {
		if !expected[r] {
			t.Errorf("unexpected remote: %s", r)
		}
	}
}

func TestListRemotesNonexistentFile(t *testing.T) {
	remotes, err := ListRemotesFromPath("/nonexistent/.trussrc")
	if err != nil {
		t.Fatalf("expected nil error for nonexistent file, got: %v", err)
	}
	if remotes != nil {
		t.Errorf("expected nil remotes, got: %v", remotes)
	}
}
