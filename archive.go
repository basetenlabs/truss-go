package truss

import (
	"archive/tar"
	"bufio"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// createArchive creates an uncompressed tar archive of the given directory,
// respecting .truss_ignore patterns. Files are placed at the root of the archive.
func createArchive(dir string) (string, error) {
	ignorePatterns, err := loadIgnorePatterns(dir)
	if err != nil {
		return "", &ArchiveError{Cause: err}
	}

	tmpFile, err := os.CreateTemp("", "truss-*.tar")
	if err != nil {
		return "", &ArchiveError{Cause: err}
	}
	tmpPath := tmpFile.Name()

	tw := tar.NewWriter(tmpFile)

	err = filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		relPath, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}

		if relPath == "." {
			return nil
		}

		if shouldIgnore(relPath, info.IsDir(), ignorePatterns) {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		// Only include regular files (like Python does)
		if !info.Mode().IsRegular() {
			return nil
		}

		header, err := tar.FileInfoHeader(info, "")
		if err != nil {
			return err
		}

		// Files go at root of archive, not in a subdirectory
		header.Name = relPath

		if err := tw.WriteHeader(header); err != nil {
			return err
		}

		file, err := os.Open(path)
		if err != nil {
			return err
		}
		defer file.Close()

		_, err = io.Copy(tw, file)
		return err
	})

	if err != nil {
		tmpFile.Close()
		os.Remove(tmpPath)
		return "", &ArchiveError{Cause: err}
	}

	if err := tw.Close(); err != nil {
		tmpFile.Close()
		os.Remove(tmpPath)
		return "", &ArchiveError{Cause: err}
	}

	if err := tmpFile.Close(); err != nil {
		os.Remove(tmpPath)
		return "", &ArchiveError{Cause: err}
	}

	return tmpPath, nil
}

func loadIgnorePatterns(dir string) ([]string, error) {
	ignorePath := filepath.Join(dir, ".truss_ignore")
	file, err := os.Open(ignorePath)
	if err != nil {
		if os.IsNotExist(err) {
			return defaultIgnorePatterns(), nil
		}
		return nil, err
	}
	defer file.Close()

	var patterns []string
	patterns = append(patterns, defaultIgnorePatterns()...)

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		patterns = append(patterns, line)
	}

	return patterns, scanner.Err()
}

func defaultIgnorePatterns() []string {
	return []string{
		".git",
		".gitignore",
		"__pycache__",
		"*.pyc",
		"*.pyo",
		".DS_Store",
		"*.swp",
		"*.swo",
		".env",
		".venv",
		"venv",
		"node_modules",
	}
}

func shouldIgnore(path string, isDir bool, patterns []string) bool {
	// Check each component of the path against patterns
	parts := strings.Split(path, string(filepath.Separator))

	for _, pattern := range patterns {
		pattern = strings.TrimSuffix(pattern, "/")

		// Check if any path component matches the pattern
		for i, part := range parts {
			if matched, _ := filepath.Match(pattern, part); matched {
				return true
			}

			// Also check partial paths for directory patterns
			partialPath := strings.Join(parts[:i+1], string(filepath.Separator))
			if matched, _ := filepath.Match(pattern, partialPath); matched {
				return true
			}
		}

		// Check full path
		if matched, _ := filepath.Match(pattern, path); matched {
			return true
		}

		// Check if path is inside an ignored directory
		if strings.HasPrefix(path, pattern+string(filepath.Separator)) || path == pattern {
			return true
		}
	}

	return false
}
