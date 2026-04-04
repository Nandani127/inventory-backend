-- +goose Up

CREATE TABLE IF NOT EXISTS users (
  id           SERIAL PRIMARY KEY,
  created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
  deleted_at   TIMESTAMPTZ,

  name         VARCHAR(100),
  username     VARCHAR(50)  NOT NULL,
  phone        VARCHAR(20),
  doj          DATE,
  salary       NUMERIC(10,2),
  password_hash VARCHAR(255) NOT NULL,
  role         VARCHAR(20)  NOT NULL CHECK (role IN ('admin','user'))
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_users_username_active
  ON users (username)
  WHERE deleted_at IS NULL;

-- +goose Down
DROP INDEX  IF EXISTS idx_users_username_active;
DROP TABLE  IF EXISTS users;