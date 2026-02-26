package truss

import "time"

// DeploymentStatus represents the current state of a deployment.
type DeploymentStatus string

const (
	StatusBuilding     DeploymentStatus = "BUILDING"
	StatusDeploying    DeploymentStatus = "DEPLOYING"
	StatusDeployingModel DeploymentStatus = "DEPLOYING_MODEL"
	StatusModelLoading DeploymentStatus = "MODEL_LOADING"
	StatusModelReady   DeploymentStatus = "MODEL_READY"
	StatusActive       DeploymentStatus = "ACTIVE"
	StatusScaledToZero DeploymentStatus = "SCALED_TO_ZERO"
	StatusFailed       DeploymentStatus = "FAILED"
	StatusUnknown      DeploymentStatus = "UNKNOWN"
)

// ModelOrigin indicates where the model originated from.
type ModelOrigin string

const (
	OriginBaseten ModelOrigin = "BASETEN"
	OriginChains  ModelOrigin = "CHAINS"
)

// PushResult contains information about a successful push operation.
type PushResult struct {
	ModelID      string
	VersionID    string
	ModelName    string
	Hostname     string
	IsDraft      bool
	InstanceType string

	client *Client
}

// PredictURL returns the URL for making predictions against this deployment.
func (r *PushResult) PredictURL() string {
	if r.IsDraft {
		return r.Hostname + "/development/predict"
	}
	return r.Hostname + "/production/predict"
}

// LogsURL returns the URL for viewing deployment logs.
func (r *PushResult) LogsURL(baseURL string) string {
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	if r.IsDraft {
		return baseURL + "/models/" + r.ModelID + "/development/logs"
	}
	return baseURL + "/models/" + r.ModelID + "/versions/" + r.VersionID + "/logs"
}

// Model represents a deployed model.
type Model struct {
	ID       string
	Name     string
	Team     *Team
	Versions []ModelVersion
}

// ModelVersion represents a specific version of a model.
type ModelVersion struct {
	ID               string
	Semver           string
	DeploymentStatus DeploymentStatus
	IsPrimary        bool
}

// Team represents a team that owns models.
type Team struct {
	ID   string
	Name string
}

// User contains information about the authenticated user.
type User struct {
	Email         string
	WorkspaceName string
}

// S3Credentials contains temporary AWS credentials for uploading.
type S3Credentials struct {
	Bucket          string
	Key             string
	AccessKeyID     string
	SecretAccessKey string
	SessionToken    string
}

// ValidationResult contains the result of a config validation.
type ValidationResult struct {
	Success  bool
	Messages []string
}

// GitInfo contains git metadata for the truss being pushed.
type GitInfo struct {
	LatestCommitSHA     string
	LatestTag           string
	CommitsSinceTag     int
	HasUncommittedChanges bool
}

// TrussEnv contains environment metadata sent with push requests.
type TrussEnv struct {
	ClientVersion  string   `json:"truss_client_version"`
	PythonVersion  string   `json:"python_version,omitempty"`
	PydanticVersion string  `json:"pydantic_version,omitempty"`
	GitInfo        *GitInfo `json:"git_info,omitempty"`
}

// pushData is internal data passed to GraphQL mutations.
type pushData struct {
	modelName                     string
	s3Key                         string
	encodedConfig                 string
	isDraft                       bool
	modelID                       string
	publish                       bool
	promote                       bool
	preservePreviousProduction    bool
	preserveEnvInstanceType       bool
	deploymentName                string
	environment                   string
	origin                        ModelOrigin
	allowTrussDownload            bool
	teamID                        string
	deployTimeoutMinutes          int
}

// modelVersionResponse is the GraphQL response for model creation.
type modelVersionResponse struct {
	ID     string `json:"id"`
	Oracle struct {
		ID       string `json:"id"`
		Name     string `json:"name"`
		Hostname string `json:"hostname"`
	} `json:"oracle"`
	InstanceType *struct {
		Name string `json:"name"`
	} `json:"instance_type"`
}

const (
	DefaultBaseURL     = "https://app.baseten.co"
	DefaultTimeout     = 30 * time.Second
	SDKVersion         = "0.14.2"
	GoVersion          = "go"
)
