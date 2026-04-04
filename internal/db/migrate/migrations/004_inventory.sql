-- +goose Up

-- Current stock snapshot per (godown, roll variant)
CREATE TABLE IF NOT EXISTS godown_inventory (
  id           SERIAL PRIMARY KEY,
  created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
  created_by   INTEGER REFERENCES users(id) ON DELETE SET NULL,
  updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_by   INTEGER REFERENCES users(id) ON DELETE SET NULL,

  godown_id    INTEGER NOT NULL REFERENCES godowns(id)       ON DELETE RESTRICT,
  roll_id      INTEGER NOT NULL REFERENCES product_rolls(id) ON DELETE RESTRICT,

  -- total metres = quantity × standard_length  (denormalised for fast reads)
  total_length NUMERIC(14,2) NOT NULL DEFAULT 0 CHECK (total_length >= 0),

  UNIQUE (godown_id, roll_id)
);

CREATE INDEX IF NOT EXISTS idx_godown_inventory_lookup
  ON godown_inventory (godown_id, roll_id);

CREATE INDEX IF NOT EXISTS idx_godown_inventory_roll
  ON godown_inventory (roll_id);

-- Full audit log of every stock movement
CREATE TABLE IF NOT EXISTS inventory_movements (
  id               SERIAL PRIMARY KEY,
  created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
  created_by       INTEGER REFERENCES users(id) ON DELETE SET NULL,

  roll_id          INTEGER NOT NULL REFERENCES product_rolls(id) ON DELETE RESTRICT,
  from_godown_id   INTEGER REFERENCES godowns(id) ON DELETE SET NULL,
  to_godown_id     INTEGER REFERENCES godowns(id) ON DELETE SET NULL,

  movement_type    VARCHAR(10) NOT NULL
                     CHECK (movement_type IN ('IN','OUT','TRANSFER')),

  -- what was moved
  length_delta     NUMERIC(14,2) NOT NULL CHECK (length_delta > 0),

  scanned_code     VARCHAR(100) NOT NULL,

  -- two-step TRANSFER state
  -- NULL  → not a TRANSFER (IN or OUT)
  -- false → TRANSFER step-1 done (in transit)
  -- true  → TRANSFER step-2 done (arrived)
  transit_complete BOOLEAN,
  completed_on     TIMESTAMPTZ,
  completed_by     INTEGER REFERENCES users(id) ON DELETE SET NULL,

  remarks          TEXT
);

CREATE INDEX IF NOT EXISTS idx_movements_roll_time
  ON inventory_movements (roll_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_movements_from_godown
  ON inventory_movements (from_godown_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_movements_to_godown
  ON inventory_movements (to_godown_id, created_at DESC);

-- Partial index: fast lookup of in-transit items
CREATE INDEX IF NOT EXISTS idx_movements_in_transit
  ON inventory_movements (id)
  WHERE movement_type = 'TRANSFER' AND transit_complete = false;

-- +goose Down
DROP INDEX IF EXISTS idx_movements_in_transit;
DROP INDEX IF EXISTS idx_movements_to_godown;
DROP INDEX IF EXISTS idx_movements_from_godown;
DROP INDEX IF EXISTS idx_movements_roll_time;
DROP TABLE IF EXISTS inventory_movements;
DROP INDEX IF EXISTS idx_godown_inventory_roll;
DROP INDEX IF EXISTS idx_godown_inventory_lookup;
DROP TABLE IF EXISTS godown_inventory;