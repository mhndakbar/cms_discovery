-- +goose Up
CREATE TYPE show_type AS ENUM ('podcast','documentary');
CREATE TABLE shows (
  id BIGSERIAL PRIMARY KEY,
  type show_type NOT NULL,
  title VARCHAR(255) NOT NULL,
  description TEXT NOT NULL,
  category_id BIGINT NOT NULL REFERENCES categories(id),
  language VARCHAR(255) NOT NULL,
  duration INT NOT NULL,
  publish_date TIMESTAMP,
  media_url VARCHAR(255) NOT NULL,
  source VARCHAR(255) NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- +goose Down
DROP TABLE shows;