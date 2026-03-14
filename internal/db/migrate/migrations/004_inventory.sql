-- +goose Up
CREATE TABLE IF NOT EXISTS godown_inventory (
  id SERIAL PRIMARY KEY,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  created_by INTEGER REFERENCES users(id) ON DELETE SET NULL,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_by INTEGER REFERENCES users(id) ON DELETE SET NULL,

  godown_id INTEGER NOT NULL REFERENCES godowns(id),
  product_id INTEGER NOT NULL REFERENCES products(id),

  stock_length NUMERIC(12,2) NOT NULL DEFAULT 0 CHECK (stock_length >= 0),

  UNIQUE (godown_id, product_id)
);

CREATE INDEX IF NOT EXISTS idx_godown_inventory_lookup
ON godown_inventory (godown_id, product_id);

CREATE TABLE IF NOT EXISTS inventory_movements (
  id SERIAL PRIMARY KEY,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  created_by INTEGER REFERENCES users(id) ON DELETE SET NULL,

  product_id INTEGER NOT NULL REFERENCES products(id),
  from_godown_id INTEGER REFERENCES godowns(id),
  to_godown_id INTEGER REFERENCES godowns(id),

  movement_type VARCHAR(10) NOT NULL CHECK (movement_type IN ('IN','OUT','TRANSFER')),
  length_delta NUMERIC(12,2) NOT NULL CHECK (length_delta > 0),

  scanned_code VARCHAR(100) NOT NULL,
  transit_complete BOOLEAN,
  completed_on TIMESTAMPTZ,
  completed_by INTEGER REFERENCES users(id) ON DELETE SET NULL,
  remarks TEXT
);

CREATE INDEX IF NOT EXISTS idx_movements_product_time
ON inventory_movements (product_id, created_at DESC);

-- +goose Down
DROP TABLE IF EXISTS inventory_movements;
DROP TABLE IF EXISTS godown_inventory;
DROP INDEX IF EXISTS idx_godown_inventory_lookup;
DROP INDEX IF EXISTS idx_movements_product_time;