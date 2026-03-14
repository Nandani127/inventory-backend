-- name: CreateUser :one
INSERT INTO users (name, username, phone, doj, salary, password_hash, role)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id, created_at, updated_at, name, username, phone, doj, salary, role;

-- name: GetUserByID :one
SELECT u.id, u.created_at, u.updated_at, u.name, u.username, u.phone, u.doj, u.salary, u.role
FROM users u
WHERE u.id = $1 AND u.deleted_at IS NULL;

-- name: GetUserByUsername :one
SELECT id, name, username, phone, doj, salary, role, password_hash
FROM users
WHERE username = $1 AND deleted_at IS NULL;

-- name: CheckUserExists :one
SELECT EXISTS (
    SELECT 1
    FROM users
    WHERE username = $1 AND deleted_at IS NULL
);

-- name: GetUsersExceptAdmin :many
SELECT id, created_at, name, username, phone, doj, salary, role
FROM users
WHERE role <> 'admin' AND deleted_at IS NULL
ORDER BY id DESC;
