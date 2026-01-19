package truss

import (
	"errors"
	"strings"
	"testing"
)

func TestAuthError(t *testing.T) {
	t.Run("with message", func(t *testing.T) {
		err := &AuthError{Message: "token expired"}
		if !strings.Contains(err.Error(), "token expired") {
			t.Errorf("expected error to contain message, got: %s", err.Error())
		}
	})

	t.Run("without message", func(t *testing.T) {
		err := &AuthError{}
		if !strings.Contains(err.Error(), "invalid or missing API key") {
			t.Errorf("expected default message, got: %s", err.Error())
		}
	})
}

func TestValidationError(t *testing.T) {
	err := &ValidationError{
		Errors:   []string{"invalid config", "missing field"},
		Warnings: []string{"deprecated option"},
	}

	errStr := err.Error()
	if !strings.Contains(errStr, "invalid config") {
		t.Errorf("expected first error in message, got: %s", errStr)
	}
}

func TestAPIError(t *testing.T) {
	t.Run("with code", func(t *testing.T) {
		err := &APIError{
			Code:    "INVALID_REQUEST",
			Message: "bad request",
		}
		errStr := err.Error()
		if !strings.Contains(errStr, "INVALID_REQUEST") {
			t.Errorf("expected code in message, got: %s", errStr)
		}
		if !strings.Contains(errStr, "bad request") {
			t.Errorf("expected message, got: %s", errStr)
		}
	})

	t.Run("without code", func(t *testing.T) {
		err := &APIError{Message: "something went wrong"}
		if !strings.Contains(err.Error(), "something went wrong") {
			t.Errorf("expected message, got: %s", err.Error())
		}
	})
}

func TestUploadError(t *testing.T) {
	cause := errors.New("connection refused")
	err := &UploadError{Cause: cause}

	if !strings.Contains(err.Error(), "connection refused") {
		t.Errorf("expected cause in message, got: %s", err.Error())
	}

	if !errors.Is(err, cause) {
		t.Error("expected Unwrap to return cause")
	}
}

func TestArchiveError(t *testing.T) {
	cause := errors.New("permission denied")
	err := &ArchiveError{Cause: cause}

	if !strings.Contains(err.Error(), "permission denied") {
		t.Errorf("expected cause in message, got: %s", err.Error())
	}

	if !errors.Is(err, cause) {
		t.Error("expected Unwrap to return cause")
	}
}

func TestConfigError(t *testing.T) {
	t.Run("with cause", func(t *testing.T) {
		cause := errors.New("file not found")
		err := &ConfigError{Message: "failed to load", Cause: cause}

		errStr := err.Error()
		if !strings.Contains(errStr, "failed to load") {
			t.Errorf("expected message, got: %s", errStr)
		}
		if !strings.Contains(errStr, "file not found") {
			t.Errorf("expected cause, got: %s", errStr)
		}

		if !errors.Is(err, cause) {
			t.Error("expected Unwrap to return cause")
		}
	})

	t.Run("without cause", func(t *testing.T) {
		err := &ConfigError{Message: "invalid value"}
		if !strings.Contains(err.Error(), "invalid value") {
			t.Errorf("expected message, got: %s", err.Error())
		}
	})
}
