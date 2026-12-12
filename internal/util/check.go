// This file validates external TOML question documents against the question bank format.
package util

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

// CheckDirectory recursively validates TOML files and collects errors across the directory.
func CheckDirectory(directory string) (int, error) {
	info, err := os.Stat(directory)
	if err != nil {
		return 0, fmt.Errorf("read directory %s: %w", directory, err)
	}
	if !info.IsDir() {
		return 0, fmt.Errorf("%s is not a directory", directory)
	}
	count := 0
	var failures []error
	// visitFile validates TOML files while continuing past individual file errors.
	visitFile := func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			failures = append(failures, fmt.Errorf("read %s: %w", path, walkErr))
			return nil
		}
		if entry.IsDir() || !strings.EqualFold(filepath.Ext(path), ".toml") {
			return nil
		}
		count++
		if err := CheckFile(path); err != nil {
			failures = append(failures, err)
		}
		return nil
	}
	if err := filepath.WalkDir(directory, visitFile); err != nil {
		failures = append(failures, err)
	}
	if count == 0 {
		failures = append(failures, fmt.Errorf("%s: no TOML files found", directory))
	}
	return count, errors.Join(failures...)
}

// CheckFile validates schema version, metadata, and every question without modifying the file.
func CheckFile(filename string) error {
	data, err := os.ReadFile(filename)
	if err != nil {
		return fmt.Errorf("read %s: %w", filename, err)
	}
	var document questionFile
	if err := toml.NewDecoder(bytes.NewReader(data)).DisallowUnknownFields().Decode(&document); err != nil {
		return fmt.Errorf("decode %s: %w", filename, err)
	}
	if document.SchemaVersion != 1 {
		return fmt.Errorf("%s: schema_version is required and must be 1", filename)
	}
	if strings.TrimSpace(document.Category) == "" || strings.TrimSpace(document.Topic) == "" {
		return fmt.Errorf("%s: category and topic are required and must not be blank", filename)
	}
	if len(document.Questions) == 0 {
		return fmt.Errorf("%s: at least one [[question]] is required", filename)
	}
	seen := make(map[string]bool)
	for i, q := range document.Questions {
		// fields lists the required text fields of a question.
		fields := []struct {
			name  string
			value string
		}{
			{"id", q.ID}, {"title", q.Title}, {"difficulty", q.Difficulty},
			{"description", q.Description}, {"url", q.URL},
		}
		for _, field := range fields {
			if strings.TrimSpace(field.value) == "" {
				return fmt.Errorf("%s: question %d: %s is required and must not be blank", filename, i+1, field.name)
			}
		}
		if q.Tags == nil {
			return fmt.Errorf("%s: question %d: tags must be a string array", filename, i+1)
		}
		if q.EstimatedMinutes <= 0 {
			return fmt.Errorf("%s: question %d: estimated_minutes must be a positive integer", filename, i+1)
		}
		if seen[q.ID] {
			return fmt.Errorf("%s: question %d: duplicate question ID %q", filename, i+1, q.ID)
		}
		seen[q.ID] = true
	}
	return nil
}
