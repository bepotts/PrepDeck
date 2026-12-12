-- Defines the Atlas-managed SQLite junction table linking questions to sessions.
CREATE TABLE session_questions (
    session_id INTEGER NOT NULL,
    question_id TEXT NOT NULL,
    PRIMARY KEY (session_id, question_id),
    FOREIGN KEY (session_id) REFERENCES sessions (id),
    FOREIGN KEY (question_id) REFERENCES questions (id)
);

CREATE INDEX session_questions_question_id_idx ON session_questions (question_id);
