// This file provides shared GORM connections and question persistence for SQLite.
package database

import (
	"database/sql"
	"fmt"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
	_ "modernc.org/sqlite"
	"net/url"
	"path/filepath"
	"prepdeck/internal/models"
	"prepdeck/internal/util"
	"strings"
)

// Open opens the existing SQLite database without applying migrations.
func Open(path string) (*gorm.DB, func() error, error) {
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

// SaveQuestion reuses existing metadata and questions without overwriting saved prompts.
func SaveQuestion(tx *gorm.DB, q util.Question) error {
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
