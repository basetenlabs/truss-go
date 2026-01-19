package truss

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type graphqlClient struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

type graphqlRequest struct {
	Query     string         `json:"query"`
	Variables map[string]any `json:"variables,omitempty"`
}

type graphqlResponse struct {
	Data   json.RawMessage `json:"data"`
	Errors []struct {
		Message    string `json:"message"`
		Extensions struct {
			Code string `json:"code"`
		} `json:"extensions"`
	} `json:"errors"`
}

func (c *graphqlClient) execute(ctx context.Context, query string, variables map[string]any, result any) error {
	reqBody := graphqlRequest{
		Query:     query,
		Variables: variables,
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/graphql/", bytes.NewReader(bodyBytes))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Api-Key "+c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode == 401 || resp.StatusCode == 403 {
		return &AuthError{Message: "invalid API key"}
	}

	if resp.StatusCode >= 400 {
		return &APIError{
			StatusCode: resp.StatusCode,
			Message:    string(respBody),
		}
	}

	var gqlResp graphqlResponse
	if err := json.Unmarshal(respBody, &gqlResp); err != nil {
		return fmt.Errorf("failed to parse response: %w", err)
	}

	if len(gqlResp.Errors) > 0 {
		return &APIError{
			Code:    gqlResp.Errors[0].Extensions.Code,
			Message: gqlResp.Errors[0].Message,
		}
	}

	if result != nil && gqlResp.Data != nil {
		if err := json.Unmarshal(gqlResp.Data, result); err != nil {
			return fmt.Errorf("failed to parse data: %w", err)
		}
	}

	return nil
}

// Query definitions

const queryWhoAmI = `
query {
    organization {
        workspace_name
    }
    user {
        email
    }
}
`

const queryS3Credentials = `
{
    model_s3_upload_credentials {
        s3_bucket
        s3_key
        aws_access_key_id
        aws_secret_access_key
        aws_session_token
    }
}
`

const queryModels = `
query Models($teamId: String, $all: Boolean) {
    models(team_id: $teamId, all: $all) {
        id
        name
        team {
            id
            name
        }
        versions {
            id
            semver
            current_deployment_status
            is_primary
        }
    }
}
`

const queryTeams = `
query Teams {
    teams {
        id
        name
    }
}
`

const queryValidation = `
query Validation($config: String!, $trussUserEnv: String) {
    truss_validation(config: $config, truss_user_env: $trussUserEnv) {
        success
        details
    }
}
`

const mutationCreateModel = `
mutation CreateModel(
    $name: String!,
    $s3Key: String!,
    $config: String!,
    $semverBump: String!,
    $trussUserEnv: String,
    $allowTrussDownload: Boolean,
    $versionName: String,
    $modelOrigin: ModelOriginType,
    $environmentName: String,
    $deployTimeoutMinutes: Int,
    $teamId: String
) {
    create_model_from_truss(
        name: $name,
        s3_key: $s3Key,
        config: $config,
        semver_bump: $semverBump,
        truss_user_env: $trussUserEnv,
        allow_truss_download: $allowTrussDownload,
        version_name: $versionName,
        model_origin: $modelOrigin,
        environment_name: $environmentName,
        deploy_timeout_minutes: $deployTimeoutMinutes,
        team_id: $teamId
    ) {
        model_version {
            id
            oracle {
                id
                name
                hostname
            }
            instance_type {
                name
            }
        }
    }
}
`

const mutationCreateDevelopmentModel = `
mutation CreateDevelopmentModel(
    $name: String!,
    $s3Key: String!,
    $config: String!,
    $trussUserEnv: String,
    $allowTrussDownload: Boolean,
    $modelOrigin: ModelOriginType,
    $deployTimeoutMinutes: Int,
    $teamId: String
) {
    deploy_draft_truss(
        name: $name,
        s3_key: $s3Key,
        config: $config,
        truss_user_env: $trussUserEnv,
        allow_truss_download: $allowTrussDownload,
        model_origin: $modelOrigin,
        deploy_timeout_minutes: $deployTimeoutMinutes,
        team_id: $teamId
    ) {
        model_version {
            id
            oracle {
                id
                name
                hostname
            }
            instance_type {
                name
            }
        }
    }
}
`

const mutationCreateModelVersion = `
mutation CreateModelVersion(
    $modelId: String!,
    $s3Key: String!,
    $config: String!,
    $semverBump: String!,
    $trussUserEnv: String,
    $scaleDownOldProduction: Boolean,
    $preserveEnvInstanceType: Boolean,
    $name: String,
    $environmentName: String,
    $deployTimeoutMinutes: Int
) {
    create_model_version_from_truss(
        model_id: $modelId,
        s3_key: $s3Key,
        config: $config,
        semver_bump: $semverBump,
        truss_user_env: $trussUserEnv,
        scale_down_old_production: $scaleDownOldProduction,
        preserve_env_instance_type: $preserveEnvInstanceType,
        name: $name,
        environment_name: $environmentName,
        deploy_timeout_minutes: $deployTimeoutMinutes
    ) {
        model_version {
            id
            oracle {
                id
                name
                hostname
            }
            instance_type {
                name
            }
        }
    }
}
`


// API methods

func (c *graphqlClient) whoAmI(ctx context.Context) (*User, error) {
	var result struct {
		Organization struct {
			WorkspaceName string `json:"workspace_name"`
		} `json:"organization"`
		User struct {
			Email string `json:"email"`
		} `json:"user"`
	}

	if err := c.execute(ctx, queryWhoAmI, nil, &result); err != nil {
		return nil, err
	}

	return &User{
		Email:         result.User.Email,
		WorkspaceName: result.Organization.WorkspaceName,
	}, nil
}

func (c *graphqlClient) getS3Credentials(ctx context.Context) (*S3Credentials, error) {
	var result struct {
		Credentials struct {
			Bucket          string `json:"s3_bucket"`
			Key             string `json:"s3_key"`
			AccessKeyID     string `json:"aws_access_key_id"`
			SecretAccessKey string `json:"aws_secret_access_key"`
			SessionToken    string `json:"aws_session_token"`
		} `json:"model_s3_upload_credentials"`
	}

	if err := c.execute(ctx, queryS3Credentials, nil, &result); err != nil {
		return nil, err
	}

	return &S3Credentials{
		Bucket:          result.Credentials.Bucket,
		Key:             result.Credentials.Key,
		AccessKeyID:     result.Credentials.AccessKeyID,
		SecretAccessKey: result.Credentials.SecretAccessKey,
		SessionToken:    result.Credentials.SessionToken,
	}, nil
}

func (c *graphqlClient) getModels(ctx context.Context, teamID string) ([]Model, error) {
	vars := map[string]any{}
	if teamID != "" {
		vars["teamId"] = teamID
	} else {
		vars["all"] = true
	}

	var result struct {
		Models []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
			Team *struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			} `json:"team"`
			Versions []struct {
				ID               string `json:"id"`
				Semver           string `json:"semver"`
				DeploymentStatus string `json:"current_deployment_status"`
				IsPrimary        bool   `json:"is_primary"`
			} `json:"versions"`
		} `json:"models"`
	}

	if err := c.execute(ctx, queryModels, vars, &result); err != nil {
		return nil, err
	}

	models := make([]Model, len(result.Models))
	for i, m := range result.Models {
		model := Model{
			ID:   m.ID,
			Name: m.Name,
		}
		if m.Team != nil {
			model.Team = &Team{ID: m.Team.ID, Name: m.Team.Name}
		}
		model.Versions = make([]ModelVersion, len(m.Versions))
		for j, v := range m.Versions {
			model.Versions[j] = ModelVersion{
				ID:               v.ID,
				Semver:           v.Semver,
				DeploymentStatus: DeploymentStatus(v.DeploymentStatus),
				IsPrimary:        v.IsPrimary,
			}
		}
		models[i] = model
	}

	return models, nil
}

func (c *graphqlClient) getTeams(ctx context.Context) ([]Team, error) {
	var result struct {
		Teams []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"teams"`
	}

	if err := c.execute(ctx, queryTeams, nil, &result); err != nil {
		return nil, err
	}

	teams := make([]Team, len(result.Teams))
	for i, t := range result.Teams {
		teams[i] = Team{ID: t.ID, Name: t.Name}
	}

	return teams, nil
}

func (c *graphqlClient) validateConfig(ctx context.Context, encodedConfig string, trussEnv string) (*ValidationResult, error) {
	vars := map[string]any{
		"config":       encodedConfig,
		"trussUserEnv": trussEnv,
	}

	var result struct {
		Validation struct {
			Success bool            `json:"success"`
			Details json.RawMessage `json:"details"`
		} `json:"truss_validation"`
	}

	if err := c.execute(ctx, queryValidation, vars, &result); err != nil {
		return nil, err
	}

	// Handle details being either a string or array of strings
	var messages []string
	if len(result.Validation.Details) > 0 {
		// Try parsing as array first
		if err := json.Unmarshal(result.Validation.Details, &messages); err != nil {
			// Try parsing as single string
			var singleMsg string
			if err := json.Unmarshal(result.Validation.Details, &singleMsg); err == nil && singleMsg != "" {
				messages = []string{singleMsg}
			}
		}
	}

	return &ValidationResult{
		Success:  result.Validation.Success,
		Messages: messages,
	}, nil
}

func (c *graphqlClient) createModel(ctx context.Context, data *pushData, trussEnv string) (*modelVersionResponse, error) {
	vars := map[string]any{
		"name":               data.modelName,
		"s3Key":              data.s3Key,
		"config":             data.encodedConfig,
		"semverBump":         "MINOR",
		"trussUserEnv":       trussEnv,
		"allowTrussDownload": data.allowTrussDownload,
	}

	if data.deploymentName != "" {
		vars["versionName"] = data.deploymentName
	}
	if data.origin != "" {
		vars["modelOrigin"] = string(data.origin)
	}
	if data.environment != "" {
		vars["environmentName"] = data.environment
	}
	if data.deployTimeoutMinutes > 0 {
		vars["deployTimeoutMinutes"] = data.deployTimeoutMinutes
	}
	if data.teamID != "" {
		vars["teamId"] = data.teamID
	}

	var result struct {
		CreateModel struct {
			ModelVersion modelVersionResponse `json:"model_version"`
		} `json:"create_model_from_truss"`
	}

	if err := c.execute(ctx, mutationCreateModel, vars, &result); err != nil {
		return nil, err
	}

	return &result.CreateModel.ModelVersion, nil
}

func (c *graphqlClient) createDevelopmentModel(ctx context.Context, data *pushData, trussEnv string) (*modelVersionResponse, error) {
	vars := map[string]any{
		"name":               data.modelName,
		"s3Key":              data.s3Key,
		"config":             data.encodedConfig,
		"trussUserEnv":       trussEnv,
		"allowTrussDownload": data.allowTrussDownload,
	}

	if data.origin != "" {
		vars["modelOrigin"] = string(data.origin)
	}
	if data.deployTimeoutMinutes > 0 {
		vars["deployTimeoutMinutes"] = data.deployTimeoutMinutes
	}
	if data.teamID != "" {
		vars["teamId"] = data.teamID
	}

	var result struct {
		DeployDraft struct {
			ModelVersion modelVersionResponse `json:"model_version"`
		} `json:"deploy_draft_truss"`
	}

	if err := c.execute(ctx, mutationCreateDevelopmentModel, vars, &result); err != nil {
		return nil, err
	}

	return &result.DeployDraft.ModelVersion, nil
}

func (c *graphqlClient) createModelVersion(ctx context.Context, data *pushData, trussEnv string) (*modelVersionResponse, error) {
	vars := map[string]any{
		"modelId":                data.modelID,
		"s3Key":                  data.s3Key,
		"config":                 data.encodedConfig,
		"semverBump":             "MINOR",
		"trussUserEnv":           trussEnv,
		"scaleDownOldProduction": !data.preservePreviousProduction,
		"preserveEnvInstanceType": data.preserveEnvInstanceType,
	}

	if data.deploymentName != "" {
		vars["name"] = data.deploymentName
	}
	if data.environment != "" {
		vars["environmentName"] = data.environment
	}
	if data.deployTimeoutMinutes > 0 {
		vars["deployTimeoutMinutes"] = data.deployTimeoutMinutes
	}

	var result struct {
		CreateVersion struct {
			ModelVersion modelVersionResponse `json:"model_version"`
		} `json:"create_model_version_from_truss"`
	}

	if err := c.execute(ctx, mutationCreateModelVersion, vars, &result); err != nil {
		return nil, err
	}

	return &result.CreateVersion.ModelVersion, nil
}

const queryModelVersionStatus = `
query ModelVersionStatus {
    models(all: true) {
        id
        versions {
            id
            current_deployment_status
        }
    }
}
`

func (c *graphqlClient) getDeploymentStatus(ctx context.Context, modelID, versionID string) (DeploymentStatus, error) {
	var result struct {
		Models []struct {
			ID       string `json:"id"`
			Versions []struct {
				ID     string `json:"id"`
				Status string `json:"current_deployment_status"`
			} `json:"versions"`
		} `json:"models"`
	}

	if err := c.execute(ctx, queryModelVersionStatus, nil, &result); err != nil {
		return StatusUnknown, err
	}

	for _, model := range result.Models {
		if model.ID == modelID {
			for _, version := range model.Versions {
				if version.ID == versionID {
					return DeploymentStatus(version.Status), nil
				}
			}
		}
	}

	return StatusUnknown, nil
}
