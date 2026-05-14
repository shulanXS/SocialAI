-- +migrate Up

-- Create images table
CREATE TABLE IF NOT EXISTS images (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title VARCHAR(255) NOT NULL,
    description TEXT,
    filename VARCHAR(255) NOT NULL UNIQUE,
    original_name VARCHAR(255) NOT NULL,
    file_path VARCHAR(512) NOT NULL,
    file_size BIGINT NOT NULL,
    content_type VARCHAR(100) NOT NULL,
    view_count INT NOT NULL DEFAULT 0,
    is_public BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_images_created_at ON images (created_at DESC);
CREATE INDEX idx_images_view_count ON images (view_count DESC);
CREATE INDEX idx_images_user_id ON images (user_id);
CREATE INDEX idx_images_is_public ON images (is_public);

-- Enable pg_trgm for fuzzy search on title
CREATE EXTENSION IF NOT EXISTS pg_trgm;
CREATE INDEX idx_images_title_trgm ON images USING GIN (title gin_trgm_ops);
