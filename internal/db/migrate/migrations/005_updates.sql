-- +goose Up
ALTER TABLE products ALTER COLUMN image TYPE TEXT;

-- +goose Down
ALTER TABLE products ALTER COLUMN image TYPE VARCHAR(50) USING image::VARCHAR(50);
