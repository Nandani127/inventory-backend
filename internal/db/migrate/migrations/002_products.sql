-- +goose Up

CREATE TABLE IF NOT EXISTS products (
  id SERIAL PRIMARY KEY,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  created_by INTEGER REFERENCES users(id) ON DELETE SET NULL,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_by INTEGER REFERENCES users(id) ON DELETE SET NULL,
  deleted_at TIMESTAMPTZ,
  deleted_by INTEGER REFERENCES users(id) ON DELETE SET NULL,

  name VARCHAR(100) NOT NULL,
  color_code VARCHAR(20) NOT NULL,
  standard_length NUMERIC(12,2) NOT NULL CHECK (standard_length > 0),

  barcode VARCHAR(100) NOT NULL,
  description TEXT,
  category VARCHAR(50),
  price NUMERIC(10,2),
  min_stock_length NUMERIC(12,2) DEFAULT 0 CHECK (min_stock_length >= 0)
);

-- unique SKU among active products
CREATE UNIQUE INDEX IF NOT EXISTS idx_products_sku_active
ON products (name, color_code, standard_length)
WHERE deleted_at IS NULL;

CREATE UNIQUE INDEX IF NOT EXISTS idx_products_barcode_active
ON products (barcode)
WHERE deleted_at IS NULL;

-- +goose Down
DROP INDEX IF EXISTS idx_products_sku_active;
DROP INDEX IF EXISTS idx_products_barcode_active;
DROP TABLE IF EXISTS products;