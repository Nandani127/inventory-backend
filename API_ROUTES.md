# API Routes & JSON Bodies

Base URL: `http://localhost:8080`

---

## 1) Auth

### POST `/api/login`
Request body:
```json
{
  "username": "admin",
  "password": "your_password"
}
```

---

## 2) Users

### POST `/api/users`
Request body:
```json
{
  "name": "John Doe",
  "username": "johndoe",
  "phone": "9876543210",
  "doj": "2026-02-23T00:00:00Z",
  "password": "123456",
  "salary": "25000.00"
}
```

### GET `/api/users`
Request body: No JSON body

---

## 3) Products

### POST `/api/products`
Request body:
```json
{
  "name": "Dysson",
  "description": "Premium fabric",
  "category": "Curtain",
  "price": "450.00",
  "color_code": "1",
  "length": "130",
  "quantity": 10,
  "min_stock": 2
}
```

### GET `/api/products`
Request body: No JSON body

### GET `/api/products/search?name=Dysson`
Request body: No JSON body

### GET `/api/products/:id`
Example: `/api/products/1`

Request body: No JSON body

### PUT `/api/products/:id`
Example: `/api/products/1`

Request body:
```json
{
  "name": "Dysson",
  "description": "Updated description",
  "category": "Curtain",
  "price": "500.00",
  "color_code": "1",
  "length": "130",
  "quantity": 15,
  "min_stock": 3
}
```

---

## 4) Godowns

### POST `/api/godowns`
Request body:
```json
{
  "name": "Main Godown",
  "location": "Surat"
}
```

---

## 5) Inventory

### POST `/api/inventory/scan`
Request body:
```json
{
  "barcode": "PRD-ABC123DEF456",
  "godown_id": 1,
  "movement_type": "IN",
  "length_delta": "650",
  "remarks": "New stock received",
  "performed_by": 1
}
```

Notes:
- `movement_type` must be `IN` or `OUT`
- Inventory is maintained using `products.total_length`
- For `IN`, godown inventory adds the product's `total_length` from the product master (request `length_delta` is ignored for stock increase)
- For `OUT`, stock is reduced by request `length_delta`
- For `OUT`, backend automatically links to a valid prior `IN` movement of the same product and godown with sufficient remaining available length
- Response includes `movement_id` so it can be referenced in future `OUT` movements

Example `OUT` body:
```json
{
  "barcode": "PRD-ABC123DEF456",
  "godown_id": 1,
  "movement_type": "OUT",
  "length_delta": "30",
  "remarks": "30m issued to customer",
  "performed_by": 1
}
```

### GET `/api/inventory/godowns/:godown_id`
Example: `/api/inventory/godowns/1`

Request body: No JSON body

---

## Quick Testing Order (Suggested)

1. `POST /api/login`
2. `POST /api/users`
3. `POST /api/products`
4. `POST /api/godowns`
5. `POST /api/inventory/scan`
6. `GET /api/products`
7. `GET /api/inventory/godowns/:godown_id`
