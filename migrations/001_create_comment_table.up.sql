CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS ltree;

CREATE TABLE IF NOT EXISTS comments (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    author_name TEXT NOT NULL,
    parent_id UUID REFERENCES AT comments(id) ON DELETE CASCADE,
    path ltree NOT NULL,
    content TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_comments_gist_path ON comments USING GIST (path);
CREATE INDEX idx_comments_parent_id ON comments (parent_id);

