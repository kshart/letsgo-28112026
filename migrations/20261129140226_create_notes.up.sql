CREATE TABLE IF NOT EXISTS notes (
    uuid UUID PRIMARY KEY,
    title VARCHAR(512) NOT NULL,
    todos JSONB NOT NULL DEFAULT '{}'::jsonb,
    todos_completed BOOLEAN NOT NULL DEFAULT false,
    created_by UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMP NOT NULL DEFAULT now(),
    updated_at TIMESTAMP NOT NULL DEFAULT now(),
    updated_uuid UUID NOT NULL,
    deleted_at TIMESTAMP,
    fts_vector tsvector GENERATED ALWAYS AS (
        setweight(to_tsvector('russian', coalesce(title, '')), 'A') ||
        setweight(to_tsvector('english', coalesce(title, '')), 'A') ||
        setweight(jsonb_to_tsvector('russian', jsonb_path_query_array(todos, '$[*].description'), '["string"]'), 'B') ||
        setweight(jsonb_to_tsvector('english', jsonb_path_query_array(todos, '$[*].description'), '["string"]'), 'B')
    ) STORED
);

CREATE INDEX idx_notes_main ON notes(created_by, deleted_at);
CREATE INDEX idx_notes_fts_vector ON notes USING GIN (fts_vector);
