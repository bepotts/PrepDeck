-- Defines the SQLite questions schema managed by Atlas for internal/draw.Question.
CREATE TABLE questions (
    id TEXT NOT NULL PRIMARY KEY,
    title TEXT NOT NULL,
    difficulty TEXT NOT NULL,
    description TEXT NOT NULL,
    -- Stores the Go string slice as a JSON array.
    tags TEXT NOT NULL DEFAULT '[]' CHECK (json_valid(tags) AND json_type(tags) = 'array'),
    url TEXT NOT NULL,
    estimated_minutes INTEGER NOT NULL,
    category_id INTEGER NOT NULL,
    topic_id INTEGER NOT NULL,
    FOREIGN KEY (category_id) REFERENCES categories (id),
    FOREIGN KEY (topic_id) REFERENCES topics (id)
);
