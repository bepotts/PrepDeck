-- Defines the Atlas-managed SQLite table recording question completions in sessions.
CREATE TABLE question_completions (
    id INTEGER PRIMARY KEY,
    question_id TEXT NOT NULL,
    session_id INTEGER NOT NULL,
    completed_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    completed INTEGER NOT NULL CHECK (completed IN (0, 1)),
    FOREIGN KEY (question_id) REFERENCES questions (id),
    FOREIGN KEY (session_id) REFERENCES sessions (id)
);
