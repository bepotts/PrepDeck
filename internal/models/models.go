// This file maps the Atlas-managed SQLite tables to GORM models.
package models

import "time"

// Category describes a preparation category.
type Category struct {
	ID          int64  `gorm:"primaryKey"`
	Name        string `gorm:"not null"`
	Description string `gorm:"not null"`
}

// Topic describes a preparation topic.
type Topic struct {
	ID          int64  `gorm:"primaryKey"`
	Name        string `gorm:"not null"`
	Description string `gorm:"not null"`
}

// Question stores a practice prompt and its category and topic references.
type Question struct {
	ID               string   `gorm:"primaryKey;not null"`
	Title            string   `gorm:"not null"`
	Difficulty       string   `gorm:"not null"`
	Description      string   `gorm:"not null"`
	Tags             []string `gorm:"type:text;serializer:json;not null;default:'[]'"`
	URL              string   `gorm:"not null"`
	EstimatedMinutes int      `gorm:"not null"`
	CategoryID       int64    `gorm:"not null"`
	TopicID          int64    `gorm:"not null"`
	Category         Category `gorm:"foreignKey:CategoryID"`
	Topic            Topic    `gorm:"foreignKey:TopicID"`
}

// Session records a practice session and its completion state.
type Session struct {
	ID         int64      `gorm:"primaryKey"`
	CreatedAt  time.Time  `gorm:"type:timestamp;not null;default:CURRENT_TIMESTAMP"`
	FinishedAt *time.Time `gorm:"type:timestamp"`
	Completed  bool       `gorm:"type:integer;not null;check:completed IN (0, 1)"`
}

// SessionQuestion links a question to a session using a composite primary key.
type SessionQuestion struct {
	SessionID  int64    `gorm:"primaryKey;autoIncrement:false;not null"`
	QuestionID string   `gorm:"primaryKey;not null;index:session_questions_question_id_idx"`
	Session    Session  `gorm:"foreignKey:SessionID"`
	Question   Question `gorm:"foreignKey:QuestionID"`
}

// QuestionCompletion records whether a question was completed within a session.
type QuestionCompletion struct {
	ID          int64     `gorm:"primaryKey"`
	QuestionID  string    `gorm:"not null"`
	SessionID   int64     `gorm:"not null"`
	CompletedAt time.Time `gorm:"type:timestamp;not null;default:CURRENT_TIMESTAMP"`
	Completed   bool      `gorm:"type:integer;not null;check:completed IN (0, 1)"`
	Question    Question  `gorm:"foreignKey:QuestionID"`
	Session     Session   `gorm:"foreignKey:SessionID"`
}
