// This file loads the embedded TOML question bank across all preparation topics.
package draw

import (
	"bytes"
	"embed"
	"fmt"
	"io/fs"
	"path"

	"github.com/pelletier/go-toml/v2"
)

//go:embed questions
var questionFiles embed.FS

// Load reads all embedded question files recursively in lexical filename order.
func Load() ([]Question, error) {
	return LoadFS(questionFiles)
}

// LoadFS loads question TOML files from a filesystem rooted at a questions directory.
// It rejects unsupported schemas and duplicate question IDs.
func LoadFS(files fs.FS) ([]Question, error) {
	var questions []Question
	seen := make(map[string]string)
	// visitFile adds each TOML document's questions while preserving its topic metadata.
	visitFile := func(filename string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || path.Ext(filename) != ".toml" {
			return nil
		}
		data, err := fs.ReadFile(files, filename)
		if err != nil {
			return fmt.Errorf("read %s: %w", filename, err)
		}
		var document questionFile
		if err := toml.NewDecoder(bytes.NewReader(data)).DisallowUnknownFields().Decode(&document); err != nil {
			return fmt.Errorf("decode %s: %w", filename, err)
		}
		if document.SchemaVersion != 1 {
			return fmt.Errorf("%s: unsupported schema_version %d", filename, document.SchemaVersion)
		}
		if document.Category == "" || document.Topic == "" || len(document.Questions) == 0 {
			return fmt.Errorf("%s: category, topic, and at least one question are required", filename)
		}
		for _, question := range document.Questions {
			if question.ID == "" {
				return fmt.Errorf("%s: question ID is required", filename)
			}
			if previous, exists := seen[question.ID]; exists {
				return fmt.Errorf("%s: duplicate question ID %q (also in %s)", filename, question.ID, previous)
			}
			seen[question.ID] = filename
			question.Category = document.Category
			question.Topic = document.Topic
			questions = append(questions, question)
		}
		return nil
	}
	if err := fs.WalkDir(files, "questions", visitFile); err != nil {
		return nil, fmt.Errorf("load question bank: %w", err)
	}
	return questions, nil
}
