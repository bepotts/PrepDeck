// This file reads session history and its problem titles without changing saved data.
package session

import (
	"context"
	"fmt"

	"prepdeck/internal/database"
)

// HistoryEntry describes a saved session's status and problem names.
type HistoryEntry struct {
	ID           int64
	Completed    bool
	ProblemNames []string
}

// historyRow represents a session joined to an optional problem title.
type historyRow struct {
	ID        int64
	Completed bool
	Title     *string
}

// History returns all sessions newest first, with problems in their session display order.
func History(ctx context.Context, path string) ([]HistoryEntry, error) {
	db, closeDB, err := database.Open(path)
	if err != nil {
		return nil, err
	}
	defer closeDB()
	var rows []historyRow
	err = db.WithContext(ctx).Table("sessions").
		Select("sessions.id, (sessions.completed OR sessions.finished_at IS NOT NULL) AS completed, questions.title").
		Joins("LEFT JOIN session_questions ON session_questions.session_id = sessions.id").
		Joins("LEFT JOIN questions ON questions.id = session_questions.question_id").
		Order("sessions.id DESC, session_questions.question_id ASC").Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("load session history: %w", err)
	}
	entries := make([]HistoryEntry, 0)
	for _, row := range rows {
		if len(entries) == 0 || entries[len(entries)-1].ID != row.ID {
			entries = append(entries, HistoryEntry{ID: row.ID, Completed: row.Completed})
		}
		if row.Title != nil {
			entry := &entries[len(entries)-1]
			entry.ProblemNames = append(entry.ProblemNames, *row.Title)
		}
	}
	return entries, nil
}
