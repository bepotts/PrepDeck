// This file persists practice sessions and their questions in an Atlas-managed SQLite database.
package session

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"path/filepath"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
	"prepdeck/internal/draw"
	"prepdeck/internal/models"

	_ "modernc.org/sqlite"
)

// Create saves three distinct questions and their session atomically without migrating the database.
func Create(ctx context.Context, path string, questions []draw.Question) (int64, error) {
	if len(questions) != 3 {
		return 0, fmt.Errorf("a session requires exactly three questions")
	}
	seen := make(map[string]bool)
	for _, q := range questions {
		if q.ID == "" || seen[q.ID] {
			return 0, fmt.Errorf("session questions must have distinct, nonempty IDs")
		}
		seen[q.ID] = true
	}
	db, closeDB, err := openDatabase(path)
	if err != nil {
		return 0, err
	}
	defer closeDB()
	record := models.Session{}
	// saveSession persists the session and all links in one transaction.
	saveSession := func(tx *gorm.DB) error {
		if err := tx.Create(&record).Error; err != nil {
			return fmt.Errorf("create session (apply Atlas migrations first): %w", err)
		}
		links := make([]models.SessionQuestion, 0, len(questions))
		for _, q := range questions {
			if err := saveQuestion(tx, q); err != nil {
				return err
			}
			links = append(links, models.SessionQuestion{SessionID: record.ID, QuestionID: q.ID})
		}
		if err := tx.Omit(clause.Associations).Create(&links).Error; err != nil {
			return fmt.Errorf("link session questions: %w", err)
		}
		return nil
	}
	if err := db.WithContext(ctx).Transaction(saveSession); err != nil {
		return 0, fmt.Errorf("save session: %w", err)
	}
	return record.ID, nil
}

// openDatabase opens the existing SQLite database without applying migrations.
func openDatabase(path string) (*gorm.DB, func() error, error) {
	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return nil, nil, fmt.Errorf("resolve database path: %w", err)
	}
	u := url.URL{Scheme: "file", Path: filepath.ToSlash(absolutePath)}
	query := u.Query()
	query.Set("mode", "rw")
	query.Set("_pragma", "foreign_keys(1)")
	u.RawQuery = query.Encode()
	db, err := sql.Open("sqlite", u.String())
	if err != nil {
		return nil, nil, fmt.Errorf("open session database: %w", err)
	}
	orm, err := gorm.Open(sqlite.New(sqlite.Config{DriverName: "sqlite", Conn: db}), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		db.Close()
		return nil, nil, fmt.Errorf("open existing database (apply Atlas migrations first): %w", err)
	}
	return orm, db.Close, nil
}

// saveQuestion reuses existing metadata and questions without overwriting saved prompts.
func saveQuestion(tx *gorm.DB, q draw.Question) error {
	category := models.Category{Name: q.Category}
	if err := tx.Where("name = ?", q.Category).FirstOrCreate(&category).Error; err != nil {
		return fmt.Errorf("save category: %w", err)
	}
	topic := models.Topic{Name: q.Topic}
	if err := tx.Where("name = ?", q.Topic).FirstOrCreate(&topic).Error; err != nil {
		return fmt.Errorf("save topic: %w", err)
	}
	tags := q.Tags
	if tags == nil {
		tags = []string{}
	}
	question := models.Question{
		ID: q.ID, Title: q.Title, Difficulty: q.Difficulty, Description: q.Description,
		Tags: tags, URL: q.URL, EstimatedMinutes: q.EstimatedMinutes,
		CategoryID: category.ID, TopicID: topic.ID,
	}
	if err := tx.Where("id = ?", q.ID).Omit(clause.Associations).FirstOrCreate(&question).Error; err != nil {
		return fmt.Errorf("save question %s: %w", q.ID, err)
	}
	return nil
}
