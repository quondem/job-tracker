-- +goose Up
CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    email VARCHAR(255) NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

DELETE FROM applications;

ALTER TABLE applications
    ADD COLUMN user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE;

CREATE INDEX idx_applications_user_id ON applications(user_id);

-- +goose Down
DROP INDEX IF EXISTS idx_applications_user_id;

ALTER TABLE applications
    DROP COLUMN IF EXISTS user_id;

DROP TABLE IF EXISTS users;
