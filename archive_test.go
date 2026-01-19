package truss

import (
	"archive/tar"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCreateArchive(t *testing.T) {
	tmpDir := t.TempDir()
	trussDir := filepath.Join(tmpDir, "my-truss")
	if err := os.Mkdir(trussDir, 0755); err != nil {
		t.Fatal(err)
	}

	// Create test files
	files := map[string]string{
		"config.yaml":       "model_name: test",
		"model/model.py":    "class Model: pass",
		"model/__init__.py": "",
		"requirements.txt":  "torch",
	}

	for path, content := range files {
		fullPath := filepath.Join(trussDir, path)
		if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(fullPath, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}

	archivePath, err := createArchive(trussDir)
	if err != nil {
		t.Fatalf("createArchive failed: %v", err)
	}
	defer os.Remove(archivePath)

	// Verify archive exists
	if _, err := os.Stat(archivePath); os.IsNotExist(err) {
		t.Fatal("archive file was not created")
	}

	// Read and verify archive contents
	archivedFiles := readArchiveFiles(t, archivePath)

	// Files should be at root of archive (no subdirectory prefix)
	expectedFiles := []string{
		"config.yaml",
		"model/model.py",
		"model/__init__.py",
		"requirements.txt",
	}

	for _, expected := range expectedFiles {
		if _, ok := archivedFiles[expected]; !ok {
			t.Errorf("expected file %q not found in archive. Found: %v", expected, archivedFiles)
		}
	}
}

func TestCreateArchiveWithTrussignore(t *testing.T) {
	tmpDir := t.TempDir()
	trussDir := filepath.Join(tmpDir, "my-truss")
	if err := os.Mkdir(trussDir, 0755); err != nil {
		t.Fatal(err)
	}

	// Create test files including ones that should be ignored
	files := map[string]string{
		"config.yaml":         "model_name: test",
		"model/model.py":      "class Model: pass",
		".trussignore":        "*.log\nsecrets/\n",
		"debug.log":           "debug output",
		"secrets/api_key.txt": "secret-key",
		"data/training.csv":   "data",
	}

	for path, content := range files {
		fullPath := filepath.Join(trussDir, path)
		if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(fullPath, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}

	archivePath, err := createArchive(trussDir)
	if err != nil {
		t.Fatalf("createArchive failed: %v", err)
	}
	defer os.Remove(archivePath)

	archivedFiles := readArchiveFiles(t, archivePath)

	// Should be included (at root of archive)
	if _, ok := archivedFiles["config.yaml"]; !ok {
		t.Error("config.yaml should be in archive")
	}
	if _, ok := archivedFiles["model/model.py"]; !ok {
		t.Error("model/model.py should be in archive")
	}
	if _, ok := archivedFiles["data/training.csv"]; !ok {
		t.Error("data/training.csv should be in archive")
	}

	// Should be excluded
	for name := range archivedFiles {
		if strings.HasSuffix(name, ".log") {
			t.Errorf("*.log files should be excluded: %s", name)
		}
		if strings.Contains(name, "secrets/") {
			t.Errorf("secrets/ directory should be excluded: %s", name)
		}
	}
}

func TestCreateArchiveDefaultIgnores(t *testing.T) {
	tmpDir := t.TempDir()
	trussDir := filepath.Join(tmpDir, "my-truss")
	if err := os.Mkdir(trussDir, 0755); err != nil {
		t.Fatal(err)
	}

	// Create files that should be ignored by default
	files := map[string]string{
		"config.yaml":            "model_name: test",
		".git/config":            "git config",
		"__pycache__/module.pyc": "bytecode",
		".DS_Store":              "mac file",
		"model.pyc":              "bytecode",
	}

	for path, content := range files {
		fullPath := filepath.Join(trussDir, path)
		if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(fullPath, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}

	archivePath, err := createArchive(trussDir)
	if err != nil {
		t.Fatalf("createArchive failed: %v", err)
	}
	defer os.Remove(archivePath)

	archivedFiles := readArchiveFiles(t, archivePath)

	// config.yaml should be included (at root)
	if _, ok := archivedFiles["config.yaml"]; !ok {
		t.Error("config.yaml should be in archive")
	}

	// These should be excluded by default
	for name := range archivedFiles {
		if strings.Contains(name, ".git/") || name == ".git" {
			t.Errorf(".git should be excluded: %s", name)
		}
		if strings.Contains(name, "__pycache__") {
			t.Errorf("__pycache__ should be excluded: %s", name)
		}
		if strings.HasSuffix(name, ".pyc") {
			t.Errorf("*.pyc should be excluded: %s", name)
		}
		if strings.HasSuffix(name, ".DS_Store") {
			t.Errorf(".DS_Store should be excluded: %s", name)
		}
	}
}

func TestShouldIgnore(t *testing.T) {
	patterns := []string{"*.log", "secrets/", "__pycache__", ".git"}

	tests := []struct {
		path   string
		isDir  bool
		ignore bool
	}{
		{"debug.log", false, true},
		{"logs/app.log", false, true},
		{"secrets/key.txt", false, true},
		{"secrets", true, true},
		{"__pycache__", true, true},
		{"__pycache__/module.pyc", false, true},
		{".git", true, true},
		{".git/config", false, true},
		{"config.yaml", false, false},
		{"model/model.py", false, false},
		{"data.json", false, false},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			result := shouldIgnore(tt.path, tt.isDir, patterns)
			if result != tt.ignore {
				t.Errorf("shouldIgnore(%q, %v) = %v, want %v", tt.path, tt.isDir, result, tt.ignore)
			}
		})
	}
}

func readArchiveFiles(t *testing.T, archivePath string) map[string]bool {
	t.Helper()

	file, err := os.Open(archivePath)
	if err != nil {
		t.Fatalf("failed to open archive: %v", err)
	}
	defer file.Close()

	// Plain tar, no gzip
	tr := tar.NewReader(file)
	files := make(map[string]bool)

	for {
		header, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("failed to read tar: %v", err)
		}
		files[header.Name] = true
	}

	return files
}
