-- name: CreateUser :one
INSERT INTO users (name, username, phone, doj, salary, password_hash, role)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id, created_at, updated_at, name, username, phone, doj, salary, role;

-- name: GetUserByID :one
SELECT id, created_at, updated_at, name, username, phone, doj, salary, role
FROM users
WHERE id = $1 AND deleted_at IS NULL;

-- name: GetUserByUsername :one
SELECT id, name, username, phone, doj, salary, role, password_hash
FROM users
WHERE username = $1 AND deleted_at IS NULL;

-- name: CheckUserExists :one
SELECT EXISTS (
  SELECT 1 FROM users
  WHERE username = $1 AND deleted_at IS NULL
);

-- name: GetUsersExceptAdmin :many
SELECT id, created_at, name, username, phone, doj, salary, role, COUNT(*) OVER() AS total_count
FROM users
WHERE role <> 'admin' AND deleted_at IS NULL
ORDER BY id DESC
LIMIT $1 OFFSET $2;

-- name: SoftDeleteUser :exec
UPDATE users
SET deleted_at = now(), updated_at = now()
WHERE id = $1 AND deleted_at IS NULL;