-- name: IncreaseInventoryByBarcode :one
WITH p AS (
  SELECT id FROM products WHERE barcode = $1 AND deleted_at IS NULL
)
INSERT INTO godown_inventory (godown_id, product_id, stock_length, created_by, updated_by)
SELECT $2, p.id, $3, $4, $4 FROM p
ON CONFLICT (godown_id, product_id)
DO UPDATE SET
  stock_length = godown_inventory.stock_length + EXCLUDED.stock_length,
  updated_at = now(),
  updated_by = EXCLUDED.updated_by
RETURNING *;

-- name: DecreaseInventoryByBarcode :one
WITH p AS (
  SELECT id FROM products WHERE barcode = $1 AND deleted_at IS NULL
)
UPDATE godown_inventory gi
SET
  stock_length = gi.stock_length - $3,
  updated_at = now(),
  updated_by = $4
FROM p
WHERE gi.godown_id = $2
  AND gi.product_id = p.id
  AND gi.stock_length >= $3
RETURNING gi.*;

-- name: CreateInventoryMovement :one
WITH p AS (
  SELECT id FROM products WHERE barcode = $1 AND deleted_at IS NULL
)
INSERT INTO inventory_movements (
  product_id, from_godown_id, to_godown_id,
  movement_type, length_delta,
  scanned_code, transit_complete, completed_on, completed_by, remarks, created_by
)
SELECT
  p.id, $2, $3,
  $4, $5,
  $1, $6, $7, $8, $9, $10
FROM p
RETURNING id;

-- name: ListGodownInventory :many
SELECT
    gi.id,
    gi.godown_id,
    g.name AS godown_name,
    gi.product_id,
    p.name AS product_name,
    p.color_code,
    p.standard_length,
    p.barcode,
    gi.stock_length,
    gi.updated_at
FROM godown_inventory gi
INNER JOIN godowns g ON g.id = gi.godown_id
INNER JOIN products p ON p.id = gi.product_id
WHERE gi.godown_id = $1
ORDER BY gi.updated_at DESC;

-- name: ListProductInventory :many
SELECT
    gi.id,
    gi.godown_id,
    g.name AS godown_name,
    gi.product_id,
    p.name AS product_name,
    p.color_code,
    p.standard_length,
    p.barcode,
    gi.stock_length,
    gi.updated_at
FROM godown_inventory gi
INNER JOIN godowns g ON g.id = gi.godown_id 
INNER JOIN products p ON p.id = gi.product_id
WHERE gi.product_id = $1
ORDER BY gi.updated_at DESC;

-- name: ListProductInventoryByProductName :many
SELECT
    gi.id,
    gi.godown_id,
    g.name AS godown_name,
    gi.product_id,
    p.name AS product_name,
    p.color_code,
    p.standard_length,
    p.barcode,
    gi.stock_length,
    gi.updated_at
FROM godown_inventory gi
INNER JOIN godowns g ON g.id = gi.godown_id 
INNER JOIN products p ON p.id = gi.product_id
WHERE gi.product_id IN (SELECT id FROM products pr WHERE pr.name = $1 AND pr.deleted_at IS NULL)
ORDER BY gi.updated_at DESC;