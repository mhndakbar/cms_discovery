-- +goose Up
CREATE TYPE show_type AS ENUM ('podcast','documentary');
CREATE TABLE shows (
  id BIGSERIAL PRIMARY KEY,
  type show_type NOT NULL,
  title VARCHAR(255) NOT NULL,
  description TEXT NOT NULL,
  category VARCHAR(255),
  language VARCHAR(255) NOT NULL,
  duration INT NOT NULL,
  publish_date TIMESTAMP,
  media_url VARCHAR(255) NOT NULL,
  source VARCHAR(255) NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_shows_type ON shows(type);
CREATE INDEX idx_shows_category ON shows(category);
CREATE INDEX idx_shows_language ON shows(language);
CREATE INDEX idx_shows_created_at ON shows(created_at DESC);
CREATE INDEX idx_shows_search ON shows USING gin(to_tsvector('english', title || ' ' || description));

-- +goose Down
DROP TABLE shows;