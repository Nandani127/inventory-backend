-- name: UpsertProductSKU :one
INSERT INTO products (
  name, description, category, price,
  color_code, barcode, standard_length,
  min_stock_length,
  created_by, updated_by
)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$9)
ON CONFLICT (name, color_code, standard_length)
WHERE deleted_at IS NULL
DO UPDATE SET
  description = COALESCE(EXCLUDED.description, products.description),
  category    = COALESCE(EXCLUDED.category, products.category),
  price       = COALESCE(EXCLUDED.price, products.price),
  barcode     = COALESCE(products.barcode, EXCLUDED.barcode),
  min_stock_length = COALESCE(EXCLUDED.min_stock_length, products.min_stock_length),
  updated_at = now(),
  updated_by = EXCLUDED.updated_by
RETURNING *;

-- name: GetProductByID :one
SELECT id, created_at, created_by, updated_at, updated_by, barcode, name, description, category, price, color_code, standard_length, min_stock_length
FROM products
WHERE id = $1 AND deleted_at IS NULL;

-- name: GetProductsByName :many
SELECT id, created_at, created_by, updated_at, updated_by, barcode, name, description, category, price, color_code, standard_length, min_stock_length
FROM products
WHERE name = $1 AND deleted_at IS NULL
ORDER BY id DESC;

-- name: ListProducts :many
SELECT id, created_at, created_by, updated_at, updated_by, name, description, category, price, color_code, standard_length, min_stock_length, barcode,
       COUNT(*) OVER() AS total_products
FROM products
WHERE deleted_at IS NULL
ORDER BY id DESC
LIMIT $1 OFFSET $2;

-- name: UpdateProduct :one
UPDATE products
SET
    name = $2,
    description = $3,
    category = $4,
    price = $5,
    color_code = $6,
    standard_length = $7,
    min_stock_length = $8,
    updated_at = NOW(),
    updated_by = $9
WHERE id = $1 AND deleted_at IS NULL
RETURNING id, created_at, created_by, updated_at, updated_by, name, description, category, price, color_code, standard_length, min_stock_length;

-- name: DeleteProduct :exec
UPDATE products
SET
    deleted_at = NOW(),
    deleted_by = $2,
    updated_at = NOW(),
    updated_by = $2
WHERE id = $1 AND deleted_at IS NULL;

-- name: GetDistinctProducts :many
SELECT DISTINCT name, color_code, standard_length
FROM products
WHERE deleted_at IS NULL
LIMIT $1 OFFSET $2;