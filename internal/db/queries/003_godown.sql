-- name: CreateGodown :one
INSERT INTO godowns (name, location)
VALUES ($1, $2)
RETURNING id, created_at, updated_at, name, location;

-- name: ListGodowns :many
SELECT id, created_at, updated_at, name, location
FROM godowns
ORDER BY created_at DESC;

-- name: UpdateGodown :one
UPDATE godowns
SET
    name = $2,
    location = $3,
    updated_at = NOW()
WHERE id = $1
RETURNING id, created_at, updated_at, name, location;

-- name: DeleteGodown :execrows
DELETE FROM godowns
WHERE id = $1;

-- name: BriefGodownList :many
SELECT id, name, location
FROM godowns
ORDER BY name ASC;

-- name: ListGodownInventory :many
-- SELECT
--     gi.id,
--     gi.godown_id,
--     g.name AS godown_name,
--     gi.product_id,
--     p.name AS product_name,
--     p.color_code,
--     p.length,
--     p.barcode,
--     gi.total_length,
--     gi.updated_at
-- FROM godown_inventory gi
-- INNER JOIN godowns g ON g.id = gi.godown_id
-- INNER JOIN products p ON p.id = gi.product_id
-- WHERE gi.godown_id = $1
-- ORDER BY gi.updated_at DESC;