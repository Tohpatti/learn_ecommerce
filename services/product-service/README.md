# Product Service

A high-performance Go microservice for product catalog management. Provides CRUD operations for products, image upload to AWS S3, and stock management via RabbitMQ events.

## Tech Stack

- **Runtime:** Go 1.24+
- **Framework:** Chi v5
- **Database:** PostgreSQL (pgx/v5)
- **Migration:** golang-migrate
- **Storage:** AWS S3 (image upload)
- **Messaging:** RabbitMQ (amqp091-go)
- **Auth:** Token introspection via Auth Service

## Features

- **GET /products** — list all products (public)
- **GET /products/:id** — product detail (public)
- **POST /products** — create product (ADMIN only)
- **PUT /products/:id** — update product (ADMIN only)
- **DELETE /products/:id** — delete product (ADMIN only)
- **POST /products/:id/image** — upload product image to S3 (ADMIN only)

## High-Level Architecture

```
┌─────────────────────────────────────────┐
│  Client Requests (HTTP)                 │
└────────────────┬────────────────────────┘
                 ↓
┌─────────────────────────────────────────┐
│  Chi Router & Middleware                │
│  (Logger, Recoverer, Auth, Authorize)   │
└────────────────┬────────────────────────┘
                 ↓
┌─────────────────────────────────────────┐
│  Handlers             (product/handler) │
└────────────────┬────────────────────────┘
                 ↓
┌─────────────────────────────────────────┐
│  Services             (product/service) │
│  - Business logic & validation          │
│  - S3 image upload/delete               │
└────────────────┬────────────────────────┘
                 ↓
┌─────────────────────────────────────────┐
│  Repository        (product/repository) │
└────────────────┬────────────────────────┘
                 ↓
┌─────────────────────────────────────────┐
│  Data Layer                             │
│  - PostgreSQL (products)                │
│  - AWS S3 (product images)              │
└─────────────────────────────────────────┘
```

### Async Stock Management

```
Order Service publishes "order.created"
  └─→ Product Service consumes event
        ├── decrease stock for each item
        │   (WITH stock >= quantity check — optimistic lock)
        └─→ publishes "stock.updated" { orderId, success }
```

## Module Structure

```
product-service/
├── cmd/
│   └── main.go                      # Entry point
├── internal/
│   ├── config/
│   │   ├── env.go                   # Environment config
│   │   ├── db.go                    # PostgreSQL connection
│   │   ├── rabbitmq.go              # RabbitMQ connection (with retry)
│   │   └── s3.go                    # AWS S3 client
│   ├── middleware/
│   │   ├── auth.go                  # Token verification via Auth Service
│   │   └── authorize.go             # Role-based access control
│   ├── product/
│   │   ├── model.go                 # Product struct
│   │   ├── dto.go                   # Request/response structs
│   │   ├── repository.go            # DB queries
│   │   ├── service.go               # Business logic
│   │   └── handler.go               # HTTP handlers
│   ├── storage/
│   │   └── s3.go                    # S3 upload/delete helpers
│   ├── messaging/
│   │   ├── events.go                # Event name constants
│   │   ├── publisher.go             # RabbitMQ publisher
│   │   └── consumer.go              # Consume order.created events
│   └── server/
│       └── server.go                # Chi router setup
├── migrations/
│   ├── 000001_create_products.up.sql
│   ├── 000001_create_products.down.sql
│   ├── 000002_add_image_url_to_products.up.sql
│   └── 000002_add_image_url_to_products.down.sql
├── Makefile
├── Dockerfile
└── .env
```

## API Endpoints

### Public Endpoints

#### `GET /products`

Returns all products ordered by creation date descending.

**Response `200`:**
```json
[
  {
    "id": "uuid",
    "name": "Product Name",
    "description": "Product description",
    "price": 99.99,
    "stock": 100,
    "imageUrl": "https://bucket.s3.region.amazonaws.com/products/uuid/image.jpg",
    "createdAt": "2024-01-01T00:00:00Z",
    "updatedAt": "2024-01-01T00:00:00Z"
  }
]
```

---

#### `GET /products/{id}`

Returns a single product by ID.

**Response `404`:**
```json
{ "message": "Product not found" }
```

---

### Protected Endpoints (ADMIN only)

All protected endpoints require:
```
Authorization: Bearer <accessToken>
Role: ADMIN
```

#### `POST /products`

Create a new product.

**Request body:**
```json
{
  "name": "Product Name",
  "description": "Optional description",
  "price": 99.99,
  "stock": 100
}
```

**Response `201`:** Product object.

---

#### `PUT /products/{id}`

Partially update a product. All fields optional — only provided fields are updated via `COALESCE`.

**Response `200`:** Updated product object.

---

#### `DELETE /products/{id}`

Delete a product by ID.

**Response `200`:**
```json
{ "message": "Product deleted successfully" }
```

---

#### `POST /products/{id}/image`

Upload a product image. Replaces existing image if one already exists (old image is deleted from S3 first).

**Request:** `multipart/form-data`
```
key: image
value: <image file>
```

**Constraints:**
- Allowed formats: `.jpg`, `.jpeg`, `.png`, `.webp`
- Max file size: 5MB

**Response `200`:** Updated product object with `imageUrl`.

---

## Database Schema

```sql
CREATE TABLE products (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name        TEXT NOT NULL,
    description TEXT,
    price       NUMERIC(10, 2) NOT NULL,
    stock       INTEGER NOT NULL DEFAULT 0,
    image_url   TEXT,
    created_at  TIMESTAMP DEFAULT NOW(),
    updated_at  TIMESTAMP DEFAULT NOW()
);
```

## RabbitMQ Events

| Exchange | Routing Key | Direction | Description |
|---|---|---|---|
| `orders` | `order.created` | Consume | Decrease stock for ordered items |
| `orders` | `stock.updated` | Publish | Result of stock deduction |

### Stock Deduction Logic

Uses an optimistic lock at the database level:

```sql
UPDATE products
SET stock = stock - $1, updated_at = NOW()
WHERE id = $2 AND stock >= $1
```

If `RowsAffected() == 0`, stock is insufficient — publishes `stock.updated` with `success: false`.

## AWS S3 Integration

Images are stored in S3 with the following key format:

```
products/<productId>/<timestamp><ext>
e.g. products/uuid/1234567890.jpg
```

The bucket is configured as **public read** — image URLs can be accessed directly in browsers without authentication.

### Required IAM Permissions

The IAM user needs the following permissions on the bucket:

```json
{
  "Action": ["s3:PutObject", "s3:GetObject", "s3:DeleteObject"],
  "Resource": "arn:aws:s3:::<bucket-name>/*"
}
```

## Environment Variables

```env
APP_ENV=development
PORT=3002

DATABASE_URL=postgresql://postgres:postgres@localhost:5432/product_service?sslmode=disable

AUTH_SERVICE_URL=http://localhost:3000
INTERNAL_API_KEY=your-internal-api-key

RABBITMQ_URL=amqp://guest:guest@localhost:5672/

AWS_ACCESS_KEY_ID=AKIA...
AWS_SECRET_ACCESS_KEY=...
AWS_REGION=ap-southeast-1
AWS_S3_BUCKET=your-bucket-name
```

For Docker, use container names: `postgres`, `auth-service`, `rabbitmq`.

## Build, Run & Validate

```bash
# Start infrastructure
docker compose up postgres rabbitmq -d

# Create database (first time only)
docker exec postgres psql -U postgres -c "CREATE DATABASE product_service;"

# Run migrations
make migrate-up

# Start service
make run
```

### Makefile Commands

```bash
make run              # go run cmd/main.go
make build            # compile to bin/product-service
make migrate-up       # run all pending migrations
make migrate-down     # rollback last migration
make migrate-create name=<name>  # create new migration files
```

### Build & Docker

```bash
make build
docker build -t product-service .
```

Health check: `GET /health`