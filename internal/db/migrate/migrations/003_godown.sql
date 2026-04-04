-- +goose Up

CREATE TABLE IF NOT EXISTS godowns (
  id         SERIAL PRIMARY KEY,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  name       VARCHAR(100) NOT NULL UNIQUE,
  location   VARCHAR(255)
);

-- +goose Down
DROP TABLE IF EXISTS godowns;