package truss

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// RemoteConfig holds configuration for a remote loaded from ~/.trussrc.
type RemoteConfig struct {
	Name     string
	APIKey   string
	BaseURL  string
	Provider string
}

// LoadConfig loads a remote configuration from ~/.trussrc by name.
// The file format is INI-style:
//
//	[remote-name]
//	remote_provider = baseten
//	api_key = your-api-key
//	remote_url = https://app.baseten.co
func LoadConfig(remoteName string) (*RemoteConfig, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("could not find home directory: %w", err)
	}

	configPath := filepath.Join(homeDir, ".trussrc")
	return LoadConfigFromPath(configPath, remoteName)
}

// LoadConfigFromPath loads a remote configuration from a specific file path.
func LoadConfigFromPath(path, remoteName string) (*RemoteConfig, error) {
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, &ConfigError{Message: fmt.Sprintf("config file not found: %s", path)}
		}
		return nil, &ConfigError{Message: "could not open config file", Cause: err}
	}
	defer file.Close()

	sections := make(map[string]map[string]string)
	var currentSection string

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}

		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			currentSection = strings.TrimPrefix(strings.TrimSuffix(line, "]"), "[")
			sections[currentSection] = make(map[string]string)
			continue
		}

		if currentSection == "" {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			value := strings.TrimSpace(parts[1])
			sections[currentSection][key] = value
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, &ConfigError{Message: "error reading config file", Cause: err}
	}

	section, ok := sections[remoteName]
	if !ok {
		return nil, &ConfigError{Message: fmt.Sprintf("remote '%s' not found in config", remoteName)}
	}

	config := &RemoteConfig{
		Name:     remoteName,
		APIKey:   section["api_key"],
		BaseURL:  section["remote_url"],
		Provider: section["remote_provider"],
	}

	if config.APIKey == "" {
		return nil, &ConfigError{Message: fmt.Sprintf("api_key not found for remote '%s'", remoteName)}
	}

	if config.BaseURL == "" {
		config.BaseURL = DefaultBaseURL
	}

	return config, nil
}

// ListRemotes returns all remote names found in ~/.trussrc.
func ListRemotes() ([]string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("could not find home directory: %w", err)
	}

	configPath := filepath.Join(homeDir, ".trussrc")
	return ListRemotesFromPath(configPath)
}

// ListRemotesFromPath returns all remote names found in the specified config file.
func ListRemotesFromPath(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	defer file.Close()

	var remotes []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			name := strings.TrimPrefix(strings.TrimSuffix(line, "]"), "[")
			remotes = append(remotes, name)
		}
	}

	return remotes, scanner.Err()
}
