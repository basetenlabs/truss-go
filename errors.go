package truss

import "fmt"

// AuthError indicates an authentication failure.
type AuthError struct {
	Message string
}

func (e *AuthError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("authentication failed: %s", e.Message)
	}
	return "authentication failed: invalid or missing API key"
}

// ValidationError indicates the truss config failed validation.
type ValidationError struct {
	Errors   []string
	Warnings []string
}

func (e *ValidationError) Error() string {
	if len(e.Errors) > 0 {
		return fmt.Sprintf("validation failed: %s", e.Errors[0])
	}
	return "validation failed"
}

// APIError indicates an error response from the Baseten API.
type APIError struct {
	Code       string
	Message    string
	StatusCode int
}

func (e *APIError) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("API error (%s): %s", e.Code, e.Message)
	}
	return fmt.Sprintf("API error: %s", e.Message)
}

// UploadError indicates a failure during S3 upload.
type UploadError struct {
	Cause error
}

func (e *UploadError) Error() string {
	return fmt.Sprintf("upload failed: %v", e.Cause)
}

func (e *UploadError) Unwrap() error {
	return e.Cause
}

// ArchiveError indicates a failure while creating the truss archive.
type ArchiveError struct {
	Cause error
}

func (e *ArchiveError) Error() string {
	return fmt.Sprintf("failed to create archive: %v", e.Cause)
}

func (e *ArchiveError) Unwrap() error {
	return e.Cause
}

// ConfigError indicates a problem with the truss configuration.
type ConfigError struct {
	Message string
	Cause   error
}

func (e *ConfigError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("config error: %s: %v", e.Message, e.Cause)
	}
	return fmt.Sprintf("config error: %s", e.Message)
}

func (e *ConfigError) Unwrap() error {
	return e.Cause
}
