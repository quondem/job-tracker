-- +goose Up
CREATE TYPE application_status AS ENUM ('applied', 'screening', 'technical', 'final', 'offer', 'rejected');

CREATE TABLE applications (
    id BIGSERIAL PRIMARY KEY,
    company VARCHAR(255) NOT NULL,
    position VARCHAR(255) NOT NULL,
    vacancy_url TEXT NOT NULL DEFAULT '',
    salary_min INTEGER,
    salary_max INTEGER,
    status application_status NOT NULL DEFAULT 'applied',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (salary_min IS NULL OR salary_max IS NULL OR salary_max >= salary_min)
);

-- +goose Down
DROP TABLE IF EXISTS applications;
DROP TYPE IF EXISTS application_status;
