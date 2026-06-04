# Order Service

A Go microservice for order management in the e-commerce platform. Handles order creation, status tracking, and cancellation. Communicates asynchronously with Product Service (stock deduction) and Payment Service (payment confirmation) via RabbitMQ.

## Tech Stack

- **Runtime:** Go 1.24+
- **Framework:** Chi v5
- **Database:** PostgreSQL (pgx/v5)
- **Migration:** golang-migrate
- **Messaging:** RabbitMQ (amqp091-go)
- **Auth:** Token introspection via Auth Service

## Features

- **POST /orders** — create a new order
- **GET /orders/me** — list all orders for the authenticated user
- **GET /orders/:id** — get order detail
- **PUT /orders/:id/cancel** — cancel a pending order

## High-Level Architecture

```
┌─────────────────────────────────────────┐
│  Client Requests (HTTP)                 │
└────────────────┬────────────────────────┘
                 ↓
┌─────────────────────────────────────────┐
│  Chi Router & Middleware                │
│  (Logger, Recoverer, Auth)              │
└────────────────┬────────────────────────┘
                 ↓
┌─────────────────────────────────────────┐
│  Handlers              (order/handler)  │
└────────────────┬────────────────────────┘
                 ↓
┌─────────────────────────────────────────┐
│  Services              (order/service)  │
│  - Validate product & stock             │
│  - Create order + items                 │
│  - Publish order.created event          │
└────────────────┬────────────────────────┘
                 ↓
┌─────────────────────────────────────────┐
│  Repository         (order/repository)  │
└────────────────┬────────────────────────┘
                 ↓
┌─────────────────────────────────────────┐
│  Data Layer                             │
│  - PostgreSQL (orders + order_items)    │
└─────────────────────────────────────────┘
```

### Async Communication Flow

```
POST /orders
  └─→ validate product (sync HTTP → product-service)
  └─→ create order (status: PENDING)
  └─→ publish "order.created" → RabbitMQ

Product Service
  └─→ consume "order.created"
  └─→ decrease stock
  └─→ publish "stock.updated" → RabbitMQ

Order Service
  └─→ consume "stock.updated"
  └─→ update order status: CONFIRMED

Payment Service
  └─→ publish "payment.completed" → RabbitMQ

Order Service
  └─→ consume "payment.completed"
  └─→ update order status: PAID / FAILED
```

## Module Structure

```
order-service/
├── cmd/
│   └── main.go                    # Entry point
├── internal/
│   ├── config/
│   │   ├── env.go                 # Environment config
│   │   ├── db.go                  # PostgreSQL connection
│   │   └── rabbitmq.go            # RabbitMQ connection (with retry)
│   ├── middleware/
│   │   ├── auth.go                # Token verification via Auth Service
│   │   └── authorize.go           # Role-based access control
│   ├── order/
│   │   ├── model.go               # Order + OrderItem structs
│   │   ├── dto.go                 # Request/response + event structs
│   │   ├── repository.go          # DB queries
│   │   ├── service.go             # Business logic
│   │   ├── handler.go             # HTTP handlers
│   │   ├── consumer.go            # Consume stock.updated events
│   │   └── payment_consumer.go    # Consume payment.completed events
│   ├── messaging/
│   │   ├── events.go              # Event name constants
│   │   └── publisher.go           # RabbitMQ publisher
│   └── server/
│       └── server.go              # Chi router setup
├── migrations/
│   ├── 000001_create_orders_table.up.sql
│   ├── 000001_create_orders_table.down.sql
│   ├── 000002_add_paid_failed_status.up.sql
│   └── 000002_add_paid_failed_status.down.sql
├── Makefile
├── Dockerfile
└── .env
```

## API Endpoints

All endpoints require:
```
Authorization: Bearer <accessToken>
```

### `POST /orders`

Create a new order. Validates product availability and stock before creating.

**Request body:**
```json
{
  "items": [
    { "productId": "uuid", "quantity": 2 },
    { "productId": "uuid", "quantity": 1 }
  ]
}
```

**Response `201`:**
```json
{
  "id": "uuid",
  "userId": "uuid",
  "status": "PENDING",
  "totalAmount": 299.97,
  "items": [
    {
      "id": "uuid",
      "productId": "uuid",
      "productName": "Product Name",
      "price": 99.99,
      "quantity": 2,
      "subtotal": 199.98
    }
  ],
  "createdAt": "2024-01-01T00:00:00Z",
  "updatedAt": "2024-01-01T00:00:00Z"
}
```

---

### `GET /orders/me`

Returns all orders belonging to the authenticated user, ordered by creation date descending.

**Response `200`:** Array of order objects.

---

### `GET /orders/{id}`

Returns a single order by ID. Only the order owner can access it.

**Response `404`** if order not found or belongs to another user.

---

### `PUT /orders/{id}/cancel`

Cancels an order. Only orders with status `PENDING` can be cancelled.

**Response `400`** if order is already `CONFIRMED`, `PAID`, or `CANCELLED`.

---

## Order Status Flow

```
PENDING
  └─→ CONFIRMED  (stock successfully deducted)
  └─→ CANCELLED  (stock deduction failed OR user cancelled)

CONFIRMED
  └─→ PAID       (payment successful)
  └─→ FAILED     (payment failed)
```

## RabbitMQ Events

| Exchange | Routing Key | Direction | Description |
|---|---|---|---|
| `orders` | `order.created` | Publish | New order created |
| `orders` | `stock.updated` | Consume | Stock deducted by Product Service |
| `payments` | `payment.completed` | Consume | Payment result from Payment Service |

## Environment Variables

```env
APP_ENV=development
PORT=3003

DATABASE_URL=postgresql://postgres:postgres@localhost:5432/order_service?sslmode=disable

AUTH_SERVICE_URL=http://localhost:3000
PRODUCT_SERVICE_URL=http://localhost:3002
INTERNAL_API_KEY=your-internal-api-key

RABBITMQ_URL=amqp://guest:guest@localhost:5672/
```

For Docker, use container names: `postgres`, `auth-service`, `product-service`, `rabbitmq`.

## Build, Run & Validate

```bash
# Start infrastructure
docker compose up postgres rabbitmq -d

# Create database (first time only)
docker exec postgres psql -U postgres -c "CREATE DATABASE order_service;"

# Run migrations
make migrate-up

# Start service
make run
```

### Makefile Commands

```bash
make run              # go run cmd/main.go
make build            # compile to bin/order-service
make migrate-up       # run all pending migrations
make migrate-down     # rollback last migration
make migrate-create name=<name>  # create new migration files
```

Health check: `GET /health`