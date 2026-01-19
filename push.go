package truss

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// PushOption configures the push operation.
type PushOption func(*pushOptions)

type pushOptions struct {
	publish                    bool
	promote                    bool
	environment                string
	deploymentName             string
	teamName                   string
	includeGitInfo             bool
	preservePreviousProduction bool
	preserveEnvInstanceType    bool
	deployTimeout              time.Duration
	allowTrussDownload         bool
	origin                     ModelOrigin
}

// Publish creates a published (production-ready) deployment instead of a draft.
func Publish() PushOption {
	return func(o *pushOptions) {
		o.publish = true
	}
}

// Promote promotes the deployment to production immediately after deploy.
func Promote() PushOption {
	return func(o *pushOptions) {
		o.promote = true
		o.publish = true
	}
}

// WithEnvironment sets the target environment for the deployment.
func WithEnvironment(env string) PushOption {
	return func(o *pushOptions) {
		o.environment = env
		o.publish = true
	}
}

// WithDeploymentName sets a custom name for the deployment.
func WithDeploymentName(name string) PushOption {
	return func(o *pushOptions) {
		o.deploymentName = name
	}
}

// WithTeam sets the team that will own the model.
func WithTeam(teamName string) PushOption {
	return func(o *pushOptions) {
		o.teamName = teamName
	}
}

// WithGitInfo includes git metadata (commit SHA, tags) in the deployment.
func WithGitInfo() PushOption {
	return func(o *pushOptions) {
		o.includeGitInfo = true
	}
}

// PreservePreviousProduction keeps the previous production deployment's autoscaling settings.
func PreservePreviousProduction() PushOption {
	return func(o *pushOptions) {
		o.preservePreviousProduction = true
	}
}

// PreserveEnvInstanceType uses the existing environment's instance type.
func PreserveEnvInstanceType() PushOption {
	return func(o *pushOptions) {
		o.preserveEnvInstanceType = true
	}
}

// WithDeployTimeout sets the maximum time for the backend deployment process.
func WithDeployTimeout(d time.Duration) PushOption {
	return func(o *pushOptions) {
		o.deployTimeout = d
	}
}

// AllowTrussDownload allows downloading the truss from the Baseten UI.
func AllowTrussDownload() PushOption {
	return func(o *pushOptions) {
		o.allowTrussDownload = true
	}
}

// WithOrigin sets the model origin (Baseten or Chains).
func WithOrigin(origin ModelOrigin) PushOption {
	return func(o *pushOptions) {
		o.origin = origin
	}
}

func (c *Client) push(ctx context.Context, trussDir, modelName string, opts ...PushOption) (*PushResult, error) {
	options := &pushOptions{
		origin: OriginBaseten,
	}
	for _, opt := range opts {
		opt(options)
	}

	absDir, err := filepath.Abs(trussDir)
	if err != nil {
		return nil, fmt.Errorf("invalid truss directory: %w", err)
	}

	configPath := filepath.Join(absDir, "config.yaml")
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return nil, &ConfigError{Message: "config.yaml not found in truss directory"}
	}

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
	encodedConfig := base64.StdEncoding.EncodeToString(configJSON)

	trussEnv := c.collectTrussEnv(absDir, options.includeGitInfo)
	trussEnvJSON, _ := json.Marshal(trussEnv)

	// Get S3 credentials
	creds, err := c.api.getS3Credentials(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get upload credentials: %w", err)
	}

	// Create and upload archive
	archivePath, err := createArchive(absDir)
	if err != nil {
		return nil, err
	}
	defer os.Remove(archivePath)

	if err := uploadToS3(ctx, archivePath, creds); err != nil {
		return nil, err
	}

	// Validate config
	validation, err := c.api.validateConfig(ctx, encodedConfig, string(trussEnvJSON))
	if err != nil {
		return nil, fmt.Errorf("validation request failed: %w", err)
	}
	if !validation.Success {
		return nil, &ValidationError{Errors: validation.Messages}
	}

	// Resolve team ID if team name provided
	var teamID string
	if options.teamName != "" {
		teams, err := c.api.getTeams(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to get teams: %w", err)
		}
		for _, t := range teams {
			if t.Name == options.teamName {
				teamID = t.ID
				break
			}
		}
		if teamID == "" {
			return nil, &ConfigError{Message: fmt.Sprintf("team '%s' not found", options.teamName)}
		}
	}

	// Check if model already exists
	var existingModelID string
	models, err := c.api.getModels(ctx, teamID)
	if err != nil {
		return nil, fmt.Errorf("failed to get models: %w", err)
	}
	for _, m := range models {
		if m.Name == modelName {
			existingModelID = m.ID
			break
		}
	}

	data := &pushData{
		modelName:                  modelName,
		s3Key:                      creds.Key,
		encodedConfig:              encodedConfig,
		isDraft:                    !options.publish && !options.promote,
		modelID:                    existingModelID,
		publish:                    options.publish,
		promote:                    options.promote,
		preservePreviousProduction: options.preservePreviousProduction,
		preserveEnvInstanceType:    options.preserveEnvInstanceType,
		deploymentName:             options.deploymentName,
		environment:                options.environment,
		origin:                     options.origin,
		allowTrussDownload:         options.allowTrussDownload,
		teamID:                     teamID,
	}

	if options.deployTimeout > 0 {
		data.deployTimeoutMinutes = int(options.deployTimeout.Minutes())
	}

	if options.promote && options.environment == "" {
		data.environment = "production"
	}

	var versionResp *modelVersionResponse

	if data.isDraft {
		versionResp, err = c.api.createDevelopmentModel(ctx, data, string(trussEnvJSON))
	} else if existingModelID == "" {
		versionResp, err = c.api.createModel(ctx, data, string(trussEnvJSON))
	} else {
		versionResp, err = c.api.createModelVersion(ctx, data, string(trussEnvJSON))
	}

	if err != nil {
		return nil, err
	}

	result := &PushResult{
		ModelID:   versionResp.Oracle.ID,
		VersionID: versionResp.ID,
		ModelName: versionResp.Oracle.Name,
		Hostname:  versionResp.Oracle.Hostname,
		IsDraft:   data.isDraft,
		client:    c,
	}

	if versionResp.InstanceType != nil {
		result.InstanceType = versionResp.InstanceType.Name
	}

	return result, nil
}

func (c *Client) collectTrussEnv(trussDir string, includeGit bool) *TrussEnv {
	env := &TrussEnv{
		ClientVersion:   SDKVersion,
		PythonVersion:   runtime.Version(),
		PydanticVersion: "",
	}

	if includeGit {
		env.GitInfo = collectGitInfo(trussDir)
	}

	return env
}

func collectGitInfo(dir string) *GitInfo {
	info := &GitInfo{}

	cmd := exec.Command("git", "rev-parse", "HEAD")
	cmd.Dir = dir
	if out, err := cmd.Output(); err == nil {
		info.LatestCommitSHA = strings.TrimSpace(string(out))
	}

	cmd = exec.Command("git", "describe", "--tags", "--abbrev=0")
	cmd.Dir = dir
	if out, err := cmd.Output(); err == nil {
		info.LatestTag = strings.TrimSpace(string(out))
	}

	if info.LatestTag != "" {
		cmd = exec.Command("git", "rev-list", info.LatestTag+"..HEAD", "--count")
		cmd.Dir = dir
		if out, err := cmd.Output(); err == nil {
			fmt.Sscanf(strings.TrimSpace(string(out)), "%d", &info.CommitsSinceTag)
		}
	}

	cmd = exec.Command("git", "status", "--porcelain")
	cmd.Dir = dir
	if out, err := cmd.Output(); err == nil {
		info.HasUncommittedChanges = len(strings.TrimSpace(string(out))) > 0
	}

	return info
}

// WaitReady polls until the deployment reaches a ready status or times out.
// For draft deployments, MODEL_READY indicates success.
// For published deployments, ACTIVE indicates success.
func (r *PushResult) WaitReady(ctx context.Context, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if time.Now().After(deadline) {
				return fmt.Errorf("timeout waiting for deployment to become ready")
			}

			status, err := r.Status(ctx)
			if err != nil {
				return fmt.Errorf("failed to get status: %w", err)
			}

			switch status {
			case StatusActive, StatusModelReady, StatusScaledToZero:
				return nil
			case StatusFailed:
				return fmt.Errorf("deployment failed")
			}
		}
	}
}

// Status returns the current deployment status.
func (r *PushResult) Status(ctx context.Context) (DeploymentStatus, error) {
	return r.client.api.getDeploymentStatus(ctx, r.ModelID, r.VersionID)
}
