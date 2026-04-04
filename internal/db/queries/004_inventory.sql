-- ─────────────────────────────────────────────────────────────────────────────
-- Stock adjustment helpers
-- ─────────────────────────────────────────────────────────────────────────────

-- name: IncreaseInventory :one
-- Upserts a godown_inventory row for the given (godown, roll).
-- total_length are ADDED to whatever is already there.
INSERT INTO godown_inventory (godown_id, roll_id, total_length, created_by, updated_by)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (godown_id, roll_id)
DO UPDATE SET
  total_length = godown_inventory.total_length + EXCLUDED.total_length,
  updated_at   = now(),
  updated_by   = EXCLUDED.updated_by
RETURNING id, godown_id, roll_id, total_length, updated_at;

-- name: DecreaseInventory :one
-- Decreases stock. Returns the updated row.
-- The WHERE total_length >= $3 guard prevents going negative;
-- if the row does not exist or stock is insufficient, ErrNoRows is returned.
UPDATE godown_inventory
SET
  total_length = total_length - $3,
  updated_at   = now(),
  updated_by   = $4
WHERE godown_id = $1
  AND roll_id   = $2
  AND total_length >= $3
RETURNING id, godown_id, roll_id, total_length, updated_at;

-- ─────────────────────────────────────────────────────────────────────────────
-- IN / OUT  (single-step)
-- ─────────────────────────────────────────────────────────────────────────────

-- name: CreateMovement :one
INSERT INTO inventory_movements (
  roll_id, from_godown_id, to_godown_id,
  movement_type, length_delta,
  scanned_code, transit_complete, remarks, created_by, completed_on, completed_by
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, now(), $10)
RETURNING id, created_at;

-- ─────────────────────────────────────────────────────────────────────────────
-- TRANSFER — two-step
-- ─────────────────────────────────────────────────────────────────────────────

-- name: InitiateTransfer :one
-- Step 1: movement created with transit_complete=false; inventory unchanged until completion
INSERT INTO inventory_movements (
  roll_id, from_godown_id, to_godown_id,
  movement_type, length_delta,
  scanned_code, transit_complete, remarks, created_by
)
VALUES ($1, $2, $3, 'TRANSFER', $4, $5, false, $6, $7)
RETURNING id, created_at, roll_id, from_godown_id, to_godown_id, length_delta, transit_complete;

-- name: CompleteTransfer :one
-- Step 2: inventory adjusted (decrease from source, increase at destination), movement marked complete
UPDATE inventory_movements
SET
  transit_complete = true,
  completed_on     = now(),
  completed_by     = $2
WHERE id = $1
  AND movement_type    = 'TRANSFER'
  AND transit_complete = false
RETURNING
  id, roll_id, from_godown_id, to_godown_id,
  length_delta, scanned_code,
  transit_complete, completed_on, completed_by, remarks, created_at;

-- name: GetMovementByID :one
SELECT
  im.id, im.created_at, im.movement_type,
  im.roll_id,
  pr.barcode, pr.standard_length,
  p.name AS product_name, p.color_code,
  im.from_godown_id, fg.name AS from_godown_name,
  im.to_godown_id,   tg.name AS to_godown_name,
  im.length_delta,
  im.scanned_code, im.transit_complete,
  im.completed_on, im.completed_by,
  im.remarks
FROM inventory_movements im
INNER JOIN product_rolls pr ON pr.id = im.roll_id
INNER JOIN products      p  ON p.id  = pr.product_id
LEFT  JOIN godowns       fg ON fg.id = im.from_godown_id
LEFT  JOIN godowns       tg ON tg.id = im.to_godown_id
WHERE im.id = $1;

-- ─────────────────────────────────────────────────────────────────────────────
-- In-transit view
-- ─────────────────────────────────────────────────────────────────────────────

-- name: ListInTransit :many
SELECT
  im.id, im.created_at,
  im.roll_id,
  pr.barcode, pr.standard_length,
  p.name AS product_name, p.color_code,
  im.from_godown_id, fg.name AS from_godown_name,
  im.to_godown_id,   tg.name AS to_godown_name,
  im.length_delta,
  im.remarks, im.created_by
FROM inventory_movements im
INNER JOIN product_rolls pr ON pr.id = im.roll_id
INNER JOIN products      p  ON p.id  = pr.product_id
INNER JOIN godowns       fg ON fg.id = im.from_godown_id
LEFT  JOIN godowns       tg ON tg.id = im.to_godown_id
WHERE im.movement_type    = 'TRANSFER'
  AND im.transit_complete = false
ORDER BY im.created_at DESC;

-- name: ListInTransitByGodownIds :many
SELECT
  im.id, im.created_at,
  im.roll_id,
  pr.barcode, pr.standard_length,
  p.name AS product_name, p.color_code,
  im.from_godown_id, fg.name AS from_godown_name,
  im.to_godown_id,   tg.name AS to_godown_name,
  im.length_delta,
  im.remarks, im.created_by
FROM inventory_movements im
INNER JOIN product_rolls pr ON pr.id = im.roll_id
INNER JOIN products      p  ON p.id  = pr.product_id
INNER JOIN godowns       fg ON fg.id = im.from_godown_id
LEFT  JOIN godowns       tg ON tg.id = im.to_godown_id
WHERE im.movement_type    = 'TRANSFER'
  AND im.transit_complete = false
  AND (sqlc.narg('from_godown_id')::int IS NULL OR im.from_godown_id = sqlc.narg('from_godown_id'))
  AND (sqlc.narg('to_godown_id')::int   IS NULL OR im.to_godown_id   = sqlc.narg('to_godown_id'))
ORDER BY im.created_at DESC;

-- ─────────────────────────────────────────────────────────────────────────────
-- Movement history  (filterable, paginated)
-- ─────────────────────────────────────────────────────────────────────────────

-- name: ListMovementHistory :many
SELECT
  im.id, im.created_at, im.movement_type,
  im.roll_id,
  pr.barcode, pr.standard_length,
  p.id AS product_id, p.name AS product_name, p.color_code,
  im.from_godown_id, fg.name AS from_godown_name, fg.location AS from_godown_location,
  im.to_godown_id,   tg.name AS to_godown_name, tg.location AS to_godown_location,
  im.length_delta,
  im.scanned_code, im.transit_complete,
  im.completed_on, im.remarks,
  u.name AS created_by_name,
  uc.name AS completed_by_name,
  COUNT(*) OVER() AS total_count
FROM inventory_movements im
INNER JOIN product_rolls pr ON pr.id = im.roll_id
INNER JOIN products      p  ON p.id  = pr.product_id
LEFT  JOIN godowns       fg ON fg.id = im.from_godown_id
LEFT  JOIN godowns       tg ON tg.id = im.to_godown_id
LEFT JOIN users         u  ON u.id  = im.created_by
LEFT JOIN users         uc ON uc.id = im.completed_by
WHERE
  ($1::varchar    IS NULL OR $1 = '' OR pr.barcode       = $1)
  AND ($2::integer    IS NULL OR $2 = 0 OR p.id             = $2)
  AND ($3::integer    IS NULL OR $3 = 0 OR im.from_godown_id = $3 OR im.to_godown_id = $3)
  AND ($4::varchar    IS NULL OR $4 = '' OR im.movement_type  = $4)
  AND ($5::timestamptz IS NULL OR im.created_at   >= $5)
  AND ($6::timestamptz IS NULL OR im.created_at   <= $6)
ORDER BY im.created_at DESC
LIMIT $7 OFFSET $8;

-- ─────────────────────────────────────────────────────────────────────────────
-- Godown inventory views
-- ─────────────────────────────────────────────────────────────────────────────

-- name: ListGodownInventory :many
-- All roll variants currently stocked in a given godown
SELECT
  gi.id,
  gi.godown_id,  g.name  AS godown_name, g.location AS godown_location,
  gi.roll_id,    pr.barcode, pr.standard_length,
  p.id AS product_id, p.name AS product_name, p.color_code,
 gi.total_length,
  gi.updated_at
FROM godown_inventory gi
INNER JOIN godowns       g  ON g.id  = gi.godown_id
INNER JOIN product_rolls pr ON pr.id = gi.roll_id
INNER JOIN products      p  ON p.id  = pr.product_id
WHERE gi.godown_id = $1
  AND pr.deleted_at IS NULL
  AND p.deleted_at  IS NULL
ORDER BY p.name ASC, pr.standard_length ASC;

-- name: ListInventoryByRollId :many
-- Which godowns hold a specific roll variant, and how much
SELECT
  gi.id,
  gi.godown_id,  g.name  AS godown_name, g.location AS godown_location,
  gi.roll_id,    pr.barcode, pr.standard_length,
  p.id AS product_id, p.name AS product_name, p.color_code,
  gi.total_length,
  gi.updated_at
FROM godown_inventory gi
INNER JOIN godowns       g  ON g.id  = gi.godown_id
INNER JOIN product_rolls pr ON pr.id = gi.roll_id
INNER JOIN products      p  ON p.id  = pr.product_id
WHERE gi.roll_id = $1
  AND pr.deleted_at IS NULL
  AND p.deleted_at  IS NULL
ORDER BY g.name ASC;

-- name: ListInventoryByRollBarcode :many
-- Which godowns hold a specific roll variant, and how much
SELECT
  gi.id,
  gi.godown_id,  g.name  AS godown_name, g.location AS godown_location,
  gi.roll_id,    pr.barcode, pr.standard_length,
  p.id AS product_id, p.name AS product_name, p.color_code,
  gi.total_length,
  gi.updated_at
FROM godown_inventory gi
INNER JOIN godowns       g  ON g.id  = gi.godown_id
INNER JOIN product_rolls pr ON pr.id = gi.roll_id
INNER JOIN products      p  ON p.id  = pr.product_id
WHERE pr.barcode = $1
  AND pr.deleted_at IS NULL
  AND p.deleted_at  IS NULL
ORDER BY g.name ASC;

-- name: ListInventoryByProduct :many
-- All roll variants of a product across all godowns
SELECT
  gi.id,
  gi.godown_id,  g.name  AS godown_name, g.location AS godown_location,
  gi.roll_id,    pr.barcode, pr.standard_length,
  p.id AS product_id, p.name AS product_name, p.color_code,
  gi.total_length,
  gi.updated_at
FROM godown_inventory gi
INNER JOIN godowns       g  ON g.id  = gi.godown_id
INNER JOIN product_rolls pr ON pr.id = gi.roll_id
INNER JOIN products      p  ON p.id  = pr.product_id
WHERE pr.product_id = $1
  AND pr.deleted_at IS NULL
  AND p.deleted_at  IS NULL
ORDER BY g.name ASC, pr.standard_length ASC;

-- ─────────────────────────────────────────────────────────────────────────────
-- Summary / dashboard
-- ─────────────────────────────────────────────────────────────────────────────

-- name: GetInventorySummary :many
-- Total stock per roll variant across ALL godowns
-- Includes below-min-stock flag
SELECT
  pr.id            AS roll_id,
  pr.barcode,
  pr.standard_length,
  p.min_stock_length,
  p.id             AS product_id,
  p.name           AS product_name,
  p.color_code,
  COALESCE(SUM(gi.total_length), 0) AS total_length,
  (COALESCE(SUM(gi.total_length), 0) < p.min_stock_length) AS below_min_stock
FROM product_rolls pr
INNER JOIN products p ON p.id = pr.product_id
LEFT  JOIN godown_inventory gi ON gi.roll_id = pr.id
WHERE pr.deleted_at IS NULL AND p.deleted_at IS NULL
GROUP BY pr.id, p.id
ORDER BY p.name ASC, pr.standard_length ASC;