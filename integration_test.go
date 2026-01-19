//go:build integration

package truss

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Run with: go test -tags=integration -v

func TestIntegrationPush(t *testing.T) {
	client, err := NewClientFromConfig("baseten")
	if err != nil {
		t.Skipf("Skipping integration test: %v", err)
	}

	// Test WhoAmI first to verify auth works
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	user, err := client.WhoAmI(ctx)
	if err != nil {
		t.Fatalf("WhoAmI failed: %v", err)
	}
	t.Logf("Authenticated as: %s (workspace: %s)", user.Email, user.WorkspaceName)

	// Test listing models
	models, err := client.Models(ctx)
	if err != nil {
		t.Fatalf("Models failed: %v", err)
	}
	t.Logf("Found %d existing models", len(models))

	// Test listing teams
	teams, err := client.Teams(ctx)
	if err != nil {
		t.Fatalf("Teams failed: %v", err)
	}
	t.Logf("Found %d teams", len(teams))

	// Get the test truss path
	wd, _ := os.Getwd()
	trussPath := filepath.Join(wd, "testdata", "simple-truss")

	if _, err := os.Stat(trussPath); os.IsNotExist(err) {
		t.Skipf("Test truss not found at %s", trussPath)
	}

	// Use unique model name to ensure fresh deployment
	modelName := fmt.Sprintf("go-sdk-test-%d", time.Now().Unix())

	// Push the truss as a draft
	ctx, cancel = context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	t.Logf("Pushing truss as draft deployment (model: %s)...", modelName)
	result, err := client.Push(ctx, trussPath, modelName)
	if err != nil {
		t.Fatalf("Push failed: %v", err)
	}

	t.Logf("Push successful!")
	t.Logf("  Model ID: %s", result.ModelID)
	t.Logf("  Version ID: %s", result.VersionID)
	t.Logf("  Model Name: %s", result.ModelName)
	t.Logf("  Predict URL: %s", result.PredictURL())
	t.Logf("  Logs URL: %s", result.LogsURL(client.BaseURL()))
	t.Logf("  Is Draft: %v", result.IsDraft)

	if !result.IsDraft {
		t.Error("Expected draft deployment")
	}

	// Poll and log status changes
	t.Log("Polling deployment status...")
	deadline := time.Now().Add(3 * time.Minute)
	lastStatus := DeploymentStatus("")
	for time.Now().Before(deadline) {
		status, err := result.Status(ctx)
		if err != nil {
			t.Logf("Status check error: %v", err)
		} else if status != lastStatus {
			t.Logf("Status changed: %s", status)
			lastStatus = status
		}

		// Check for ready states
		switch status {
		case StatusActive, StatusModelReady, StatusScaledToZero:
			t.Logf("Deployment is ready! Final status: %s", status)
			return
		case StatusFailed:
			t.Fatalf("Deployment FAILED!")
		}

		time.Sleep(10 * time.Second)
	}
	t.Fatalf("Timeout waiting for deployment. Last status: %s", lastStatus)
}

func TestIntegrationValidate(t *testing.T) {
	client, err := NewClientFromConfig("baseten")
	if err != nil {
		t.Skipf("Skipping integration test: %v", err)
	}

	wd, _ := os.Getwd()
	trussPath := filepath.Join(wd, "testdata", "simple-truss")

	if _, err := os.Stat(trussPath); os.IsNotExist(err) {
		t.Skipf("Test truss not found at %s", trussPath)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	result, err := client.Validate(ctx, trussPath)
	if err != nil {
		t.Fatalf("Validate failed: %v", err)
	}

	t.Logf("Validation result: success=%v, messages=%v", result.Success, result.Messages)
}
