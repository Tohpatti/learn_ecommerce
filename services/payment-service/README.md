# Payment Service

A Go microservice for payment processing in the e-commerce platform. Integrates with Midtrans Snap for payment gateway, handles webhook notifications, and publishes payment results to Order Service via RabbitMQ.

## Tech Stack

- **Runtime:** Go 1.24+
- **Framework:** Chi v5
- **Database:** PostgreSQL (pgx/v5)
- **Migration:** golang-migrate
- **Payment Gateway:** Midtrans Snap
- **Messaging:** RabbitMQ (amqp091-go)
- **Auth:** Token introspection via Auth Service

## Features

- **POST /payments** — create payment and get Midtrans Snap token
- **GET /payments/:orderId** — check payment status for an order
- **POST /payments/webhook** — receive payment notifications from Midtrans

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
│  Handlers            (payment/handler)  │
└────────────────┬────────────────────────┘
                 ↓
┌─────────────────────────────────────────┐
│  Services            (payment/service)  │
│  - Create Midtrans Snap token           │
│  - Verify webhook signature             │
│  - Publish payment.completed event      │
└────────────────┬────────────────────────┘
                 ↓
┌─────────────────────────────────────────┐
│  Repository       (payment/repository)  │
└────────────────┬────────────────────────┘
                 ↓
┌─────────────────────────────────────────┐
│  Data Layer                             │
│  - PostgreSQL (payments)                │
└─────────────────────────────────────────┘
```

### Payment Flow

```
Client POST /payments { orderId, amount }
  └─→ Payment Service
        ├── save payment record (PENDING)
        ├── request Snap token from Midtrans API
        ├── update record with snap_token
        └─→ return { snapToken, redirectUrl }

Client opens redirectUrl in browser
  └─→ Midtrans hosted payment page
  └─→ User completes payment

Midtrans POST /payments/webhook
  └─→ Payment Service
        ├── verify signature
        ├── update payment status (PAID/FAILED)
        └─→ publish "payment.completed" → RabbitMQ

Order Service
  └─→ consume "payment.completed"
  └─→ update order status: PAID / FAILED
```

## Module Structure

```
payment-service/
├── cmd/
│   └── main.go                      # Entry point
├── internal/
│   ├── config/
│   │   ├── env.go                   # Environment config
│   │   ├── db.go                    # PostgreSQL connection
│   │   ├── rabbitmq.go              # RabbitMQ connection (with retry)
│   │   └── s3.go                    # (reserved for future use)
│   ├── middleware/
│   │   ├── auth.go                  # Token verification via Auth Service
│   │   └── authorize.go             # Role-based access control
│   ├── payment/
│   │   ├── model.go                 # Payment struct
│   │   ├── dto.go                   # Request/response + event structs
│   │   ├── repository.go            # DB queries
│   │   ├── service.go               # Business logic
│   │   ├── handler.go               # HTTP handlers
│   │   └── midtrans.go              # Midtrans API client
│   ├── messaging/
│   │   ├── events.go                # Event name constants
│   │   └── publisher.go             # RabbitMQ publisher
│   └── server/
│       └── server.go                # Chi router setup
├── migrations/
│   ├── 000001_create_payments_table.up.sql
│   └── 000001_create_payments_table.down.sql
├── Makefile
├── Dockerfile
└── .env
```

## API Endpoints

### `POST /payments` *(protected)*

Create a payment for an order. Returns a Midtrans Snap token and redirect URL for the hosted payment page.

**Request body:**
```json
{
  "orderId": "uuid",
  "amount": 299.97
}
```

**Response `201`:**
```json
{
  "id": "uuid",
  "orderId": "uuid",
  "userId": "uuid",
  "amount": 299.97,
  "status": "PENDING",
  "snapToken": "abc123...",
  "snapRedirectUrl": "https://app.sandbox.midtrans.com/snap/v3/redirection/abc123",
  "createdAt": "2024-01-01T00:00:00Z",
  "updatedAt": "2024-01-01T00:00:00Z"
}
```

Client should redirect user to `snapRedirectUrl` to complete payment.

---

### `GET /payments/{orderId}` *(protected)*

Check payment status for a specific order. Only the payment owner can access it.

**Response `200`:** Payment object with current status.

---

### `POST /payments/webhook` *(public)*

Receives payment status notifications from Midtrans. This endpoint is called by Midtrans — not by the client directly.

Verifies the request signature using:
```
SHA512(order_id + status_code + gross_amount + server_key)
```

Always returns `200 OK` to prevent Midtrans from retrying.

---

## Payment Status Flow

```
PENDING  → payment created, waiting for user to pay
PAID     → payment successful (settlement/capture + fraud accept)
FAILED   → payment denied, cancelled, or expired
EXPIRED  → payment page expired without action
```

## RabbitMQ Events

| Exchange | Routing Key | Direction | Description |
|---|---|---|---|
| `payments` | `payment.completed` | Publish | Payment result (PAID/FAILED) |

## Midtrans Integration

Uses **Midtrans Snap** — a hosted payment page that supports multiple payment methods (credit card, bank transfer, e-wallet, etc.).

### Test Credentials (Sandbox)

```
Credit Card : 4811 1111 1111 1114
CVV         : 123
Expiry      : 01/25
OTP         : 112233
```

### Webhook Setup

Midtrans requires a public URL to send payment notifications. For local development, use ngrok:

```bash
ngrok http 8000
```

Set the notification URL in Midtrans Dashboard:
```
Settings → Payment → Payment Notification URL
→ https://<ngrok-url>/payments/webhook
```

### Retry on Failure

If payment creation fails after saving the record (e.g., Midtrans API error), the payment record is automatically deleted — allowing the user to retry without getting a "payment already exists" error.

## Environment Variables

```env
APP_ENV=development
PORT=3004

DATABASE_URL=postgresql://postgres:postgres@localhost:5432/payment_service?sslmode=disable

AUTH_SERVICE_URL=http://localhost:3000
INTERNAL_API_KEY=your-internal-api-key

RABBITMQ_URL=amqp://guest:guest@localhost:5672/

MIDTRANS_SERVER_KEY=SB-Mid-server-xxxxxx
MIDTRANS_ENV=sandbox
```

For Docker, use container names: `postgres`, `auth-service`, `rabbitmq`.

## Build, Run & Validate

```bash
# Start infrastructure
docker compose up postgres rabbitmq -d

# Create database (first time only)
docker exec postgres psql -U postgres -c "CREATE DATABASE payment_service;"

# Run migrations
make migrate-up

# Start service
make run
```

### Makefile Commands

```bash
make run              # go run cmd/main.go
make build            # compile to bin/payment-service
make migrate-up       # run all pending migrations
make migrate-down     # rollback last migration
make migrate-create name=<name>  # create new migration files
```

Health check: `GET /health`