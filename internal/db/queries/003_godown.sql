-- name: CreateGodown :one
INSERT INTO godowns (name, location)
VALUES ($1, $2)
RETURNING id, created_at, updated_at, name, location;

-- name: GetGodownByID :one
SELECT id, created_at, updated_at, name, location
FROM godowns WHERE id = $1;

-- name: ListGodowns :many
SELECT id, created_at, updated_at, name, location
FROM godowns
ORDER BY created_at DESC;

-- name: BriefGodownList :many
SELECT id, name, location
FROM godowns
ORDER BY name ASC;

-- name: UpdateGodown :one
UPDATE godowns
SET name = $2, location = $3, updated_at = now()
WHERE id = $1
RETURNING id, created_at, updated_at, name, location;

-- name: DeleteGodown :execrows
DELETE FROM godowns WHERE id = $1;