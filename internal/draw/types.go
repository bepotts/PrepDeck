// This file defines the question bank data models and TOML document structure.
package draw

// Question contains a practice prompt and the topic metadata from its source file.
type Question struct {
	ID               string   `toml:"id"`
	Title            string   `toml:"title"`
	Difficulty       string   `toml:"difficulty"`
	Description      string   `toml:"description"`
	Tags             []string `toml:"tags"`
	URL              string   `toml:"url"`
	EstimatedMinutes int      `toml:"estimated_minutes"`
	Category         string   `toml:"-"`
	Topic            string   `toml:"-"`
}

// questionFile represents the versioned TOML document containing a topic's questions.
type questionFile struct {
	SchemaVersion int        `toml:"schema_version"`
	Category      string     `toml:"category"`
	Topic         string     `toml:"topic"`
	Questions     []Question `toml:"question"`
}
