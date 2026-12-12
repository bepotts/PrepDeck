// This file persists practice sessions and their questions in an Atlas-managed SQLite database.
package session

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"path/filepath"
	"strings"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
	"prepdeck/internal/models"
	"prepdeck/internal/util"

	_ "modernc.org/sqlite"
)

// Unfinished returns the latest unfinished session and its saved questions, if any.
func Unfinished(ctx context.Context, path string) (int64, []util.Question, error) {
	db, closeDB, err := openDatabase(path)
	if err != nil {
		return 0, nil, err
	}
	defer closeDB()
	db = db.WithContext(ctx)
	var record models.Session
	err = db.Where("completed = ? AND finished_at IS NULL", false).Order("id DESC").First(&record).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, nil, nil
	}
	if err != nil {
		return 0, nil, fmt.Errorf("find unfinished session: %w", err)
	}
	var links []models.SessionQuestion
	if err := db.Where("session_id = ?", record.ID).Order("question_id").Preload("Question.Category").Preload("Question.Topic").Find(&links).Error; err != nil {
		return 0, nil, fmt.Errorf("load session questions: %w", err)
	}
	if len(links) != 3 {
		return 0, nil, fmt.Errorf("session %d has %d questions, expected three", record.ID, len(links))
	}
	questions := make([]util.Question, 0, len(links))
	for _, link := range links {
		q := link.Question
		questions = append(questions, util.Question{
			ID: q.ID, Title: q.Title, Difficulty: q.Difficulty, Description: q.Description,
			Tags: q.Tags, URL: q.URL, EstimatedMinutes: q.EstimatedMinutes,
			Category: q.Category.Name, Topic: q.Topic.Name,
		})
	}
	return record.ID, questions, nil
}

// Create saves three distinct questions and their session atomically without migrating the database.
func Create(ctx context.Context, path string, questions []util.Question) (int64, error) {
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
	// A leading slash keeps Windows drive letters in the URI path rather than its authority.
	uriPath := filepath.ToSlash(absolutePath)
	if !strings.HasPrefix(uriPath, "/") {
		uriPath = "/" + uriPath
	}
	u := url.URL{Scheme: "file", Path: uriPath}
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
func saveQuestion(tx *gorm.DB, q util.Question) error {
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
