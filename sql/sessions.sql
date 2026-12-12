-- Defines the SQLite sessions table managed by Atlas.
CREATE TABLE sessions (
    id INTEGER PRIMARY KEY,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    finished_at TIMESTAMP,
    completed INTEGER NOT NULL CHECK (completed IN (0, 1))
);
