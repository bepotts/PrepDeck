// This file verifies retry rollback and cancellation for serialized SQLite transactions.
package session_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"gorm.io/gorm"
	"prepdeck/internal/database"
	"prepdeck/internal/models"
)

// busyError simulates the driver's SQLITE_BUSY result after a transaction has begun.
type busyError struct{}

// Error describes a transient SQLite lock failure.
func (busyError) Error() string { return "database is busy" }

// Code returns SQLite's transient writer-contention result code.
func (busyError) Code() int { return 5 }

// TestWriteTransactionRetry verifies a failed attempt is rolled back before retrying.
func TestWriteTransactionRetry(t *testing.T) {
	path := filepath.Join(t.TempDir(), "retry.db")
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	db, closeDB, err := database.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer closeDB()
	schema, err := os.ReadFile(filepath.Join("..", "..", "sql", "categories.sql"))
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(string(schema)).Error; err != nil {
		t.Fatal(err)
	}
	attempts := 0
	// writeCategory fails once after an insert to verify the failed insert is rolled back.
	writeCategory := func(tx *gorm.DB) error {
		attempts++
		category := models.Category{Name: "retry"}
		if err := tx.Create(&category).Error; err != nil {
			return err
		}
		if attempts == 1 {
			return busyError{}
		}
		return nil
	}
	if err := database.WriteTransaction(context.Background(), db, writeCategory); err != nil {
		t.Fatal(err)
	}
	var count int64
	if err := db.Model(&models.Category{}).Count(&count).Error; err != nil || count != 1 || attempts != 2 {
		t.Fatalf("count=%d attempts=%d error=%v", count, attempts, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	// cancelWrite cancels after a transient failure so retry waiting must honor cancellation.
	cancelWrite := func(tx *gorm.DB) error {
		cancel()
		return busyError{}
	}
	if err := database.WriteTransaction(ctx, db, cancelWrite); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation: %v", err)
	}
}
