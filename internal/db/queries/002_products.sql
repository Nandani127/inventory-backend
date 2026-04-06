-- name: CreateProduct :one
INSERT INTO products (name, color_code, description, image, min_stock_length, remark, created_by, updated_by)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING id, created_at, updated_at, name, color_code, description, image, min_stock_length, remark;

-- name: GetProductByID :one
SELECT
  p.id, p.created_at, p.updated_at, p.name, p.color_code,
  p.description, p.image, p.min_stock_length, p.remark, p.status,
  COALESCE(SUM(gi.total_length), 0) AS total_avail_length
FROM products p
LEFT JOIN product_rolls pr ON pr.product_id = p.id AND pr.deleted_at IS NULL
LEFT JOIN godown_inventory gi ON gi.roll_id = pr.id
WHERE p.id = $1 AND p.deleted_at IS NULL
GROUP BY p.id;

-- name: ListOtherVariantsByName :many
-- Returns products with same name but different color, excluding the current product.
SELECT id, created_at, updated_at, name, color_code, description, image, min_stock_length, remark, status
FROM products
WHERE deleted_at IS NULL
  AND name = sqlc.arg(name)
  AND id <> sqlc.arg(current_id)
  AND color_code <> sqlc.arg(color_code)
ORDER BY color_code ASC;

-- name: ListProducts :many
SELECT
  id, created_at, updated_at, name, color_code,
  description, image, min_stock_length, remark, status,
  COUNT(*) OVER() AS total_count
FROM products
WHERE deleted_at IS NULL
ORDER BY id DESC
LIMIT $1 OFFSET $2;

-- name: SearchProducts :many
-- partial ILIKE search on name, exact on color_code (pass NULL/empty to skip either filter)
SELECT
  id, created_at, updated_at, name, color_code,
  description, image, min_stock_length, remark, status,
  COUNT(*) OVER() AS total_count
FROM products
WHERE deleted_at IS NULL
  AND ($1::varchar IS NULL OR $1 = '' OR name ILIKE '%' || $1 || '%')
  AND ($2::varchar IS NULL OR $2 = '' OR color_code = $2)
ORDER BY name ASC
LIMIT $3 OFFSET $4;

-- name: UpdateProduct :one
UPDATE products
SET
  name          = $2,
  color_code    = $3,
  description   = $4,
  image         = $5,
  min_stock_length = $6,
  remark        = $7,
  status        = $8,
  updated_at    = now(),
  updated_by    = $9
WHERE id = $1 AND deleted_at IS NULL
RETURNING id, created_at, updated_at, name, color_code, description, image, min_stock_length, remark, status;

-- name: UpdateProductStatus :one
UPDATE products
SET
  status        = $2,
  updated_at    = now(),
  updated_by    = $3
WHERE id = $1 AND deleted_at IS NULL
RETURNING id, created_at, updated_at, name, color_code, description, image, min_stock_length, remark, status;

-- name: SoftDeleteProduct :exec
UPDATE products
SET deleted_at = now(), deleted_by = $2
WHERE id = $1 AND deleted_at IS NULL;

-- name: GetProductWithRolls :one
-- Returns the product row; rolls fetched separately via ListRollsByProduct
SELECT id, created_at, updated_at, name, color_code, description, image, min_stock_length, remark, status
FROM products
WHERE id = $1 AND deleted_at IS NULL;

-- name: GetProductsName :many
SELECT id, name, color_code
FROM products
WHERE deleted_at IS NULL;

-- name: GetProductImage :one
SELECT image
FROM products
WHERE id = $1 AND deleted_at IS NULL;

-- ============================ Rolls ============================

-- name: AddProductRoll :one
INSERT INTO product_rolls (product_id, standard_length, price, barcode, created_by, updated_by)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id, created_at, updated_at, product_id, standard_length, price,barcode;

-- name: GetRollByID :one
SELECT
  pr.id, pr.created_at, pr.updated_at,
  pr.product_id, pr.standard_length, pr.price, pr.barcode,
  p.name AS product_name, p.color_code, p.description
FROM product_rolls pr
INNER JOIN products p ON p.id = pr.product_id
WHERE pr.id = $1 AND pr.deleted_at IS NULL AND p.deleted_at IS NULL;

-- name: GetRollByBarcode :one
SELECT
  pr.id, pr.created_at, pr.updated_at,
  pr.product_id, pr.standard_length, pr.price, pr.barcode,
  p.name AS product_name, p.color_code, p.description
FROM product_rolls pr
INNER JOIN products p ON p.id = pr.product_id
WHERE pr.barcode = $1 AND pr.deleted_at IS NULL AND p.deleted_at IS NULL;

-- name: GetRollDetailsByBarcode :one
SELECT
  pr.id, pr.standard_length, pr.barcode,
  p.name AS product_name, p.color_code,  p.image,
  COALESCE(SUM(gi.total_length), 0) AS total_length
FROM product_rolls pr
INNER JOIN products p ON p.id = pr.product_id
LEFT JOIN godown_inventory gi ON gi.roll_id = pr.id
WHERE pr.barcode = $1 AND pr.deleted_at IS NULL AND p.deleted_at IS NULL
GROUP BY pr.id, p.id;

-- name: ListRollsByProduct :many
SELECT
  pr.id, pr.created_at, pr.updated_at,
  pr.product_id, pr.standard_length, pr.price, pr.barcode,
  p.name AS product_name, p.color_code
FROM product_rolls pr
INNER JOIN products p ON p.id = pr.product_id
WHERE pr.product_id = $1 AND pr.deleted_at IS NULL
ORDER BY pr.standard_length ASC;

-- name: ListRolls :many
-- Full paginated roll list with parent product info
SELECT
  pr.id, pr.created_at, pr.updated_at,
  pr.product_id, pr.standard_length, pr.price, pr.barcode,
  p.name AS product_name, p.color_code,
  COUNT(*) OVER() AS total_count
FROM product_rolls pr
INNER JOIN products p ON p.id = pr.product_id
WHERE pr.deleted_at IS NULL AND p.deleted_at IS NULL
  AND ($1::varchar IS NULL OR p.name ILIKE '%' || $1 || '%')
ORDER BY p.name ASC, pr.standard_length ASC
LIMIT $2 OFFSET $3;

-- name: UpdateRoll :one
UPDATE product_rolls
SET
  standard_length = $2,
  price           = $3,
  updated_at      = now(),
  updated_by      = $4
WHERE id = $1 AND deleted_at IS NULL
RETURNING id, created_at, updated_at, product_id, standard_length, price, barcode;

-- name: SoftDeleteRoll :exec
UPDATE product_rolls
SET deleted_at = now(), deleted_by = $2, updated_at = now(), updated_by = $2
WHERE id = $1 AND deleted_at IS NULL;