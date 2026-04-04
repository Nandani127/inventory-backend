-- +goose Up

CREATE TABLE IF NOT EXISTS products (
  id           SERIAL PRIMARY KEY,
  created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
  created_by   INTEGER REFERENCES users(id) ON DELETE SET NULL,
  updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_by   INTEGER REFERENCES users(id) ON DELETE SET NULL,
  deleted_at   TIMESTAMPTZ,
  deleted_by   INTEGER REFERENCES users(id) ON DELETE SET NULL,

  name         VARCHAR(100) NOT NULL,
  color_code   VARCHAR(20)  NOT NULL,
  description  TEXT,
  min_stock_length NUMERIC(12,2) CHECK (min_stock_length >= 0),
  image        VARCHAR(50),
  remark      TEXT,
  status      VARCHAR(20)  NOT NULL CHECK (status IN ('in-stock','deactivated','out-of-stock')) DEFAULT 'in-stock'
);

-- A product SKU = name + color_code (active records only)
CREATE UNIQUE INDEX IF NOT EXISTS idx_products_sku_active
  ON products (name, color_code)
  WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS product_rolls (
  id              SERIAL PRIMARY KEY,
  created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
  created_by      INTEGER REFERENCES users(id) ON DELETE SET NULL,
  updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_by      INTEGER REFERENCES users(id) ON DELETE SET NULL,
  deleted_at      TIMESTAMPTZ,
  deleted_by      INTEGER REFERENCES users(id) ON DELETE SET NULL,

  product_id      INTEGER NOT NULL REFERENCES products(id) ON DELETE RESTRICT,

  -- length of one roll in this variant (e.g. 50.00 metres)
  standard_length NUMERIC(12,2) NOT NULL CHECK (standard_length > 0),
  price        NUMERIC(10,2),
  -- deterministic barcode: SHA1( product_id | standard_length )
  barcode         VARCHAR(100) NOT NULL
);

-- Barcode must be unique across active rolls
CREATE UNIQUE INDEX IF NOT EXISTS idx_rolls_barcode_active
  ON product_rolls (barcode)
  WHERE deleted_at IS NULL;

-- +goose Down
DROP INDEX IF EXISTS idx_products_sku_active;
DROP TABLE IF EXISTS products;
DROP INDEX IF EXISTS idx_rolls_barcode_active;
DROP TABLE IF EXISTS product_rolls;