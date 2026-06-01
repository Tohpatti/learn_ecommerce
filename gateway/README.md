# API Gateway

NGINX-based API gateway for the e-commerce microservice platform. Serves as the single entry point for all client requests, handling routing, rate limiting, and centralized authentication.

## Tech Stack

- **Gateway:** NGINX (Alpine)
- **Auth:** Subrequest-based token verification via Auth Service (`auth_request`)
- **Rate Limiting:** Per-IP request limiting via `limit_req_zone`

## Features

- **Single entry point** — all services accessible via port 8000
- **Routing** — forwards requests to the appropriate microservice
- **Rate limiting** — 10 requests/second per IP with burst of 20
- **Centralized auth** — validates JWT tokens via Auth Service before forwarding protected routes

## Architecture

```
Client
  └─→ NGINX Gateway :8000
        ├── /auth/*        → Auth Service :3000
        ├── /users/*       → User Service :3001  (auth_request)
        ├── /products      → Product Service :3002
        ├── /orders        → Order Service :3003  (auth_request)
        ├── /payments/webhook → Payment Service :3004 (public)
        └── /payments      → Payment Service :3004  (auth_request)
```

### Auth Request Flow

For protected routes, NGINX performs an internal subrequest to Auth Service before forwarding:

```
Client → NGINX (GET /users/me)
  └─→ Internal subrequest: GET /auth/internal/verify
        └─→ Auth Service validates token
              ├── valid   → NGINX forwards to User Service
              └── invalid → NGINX returns 401 to client
```

The `Authorization` header is forwarded to the verification endpoint. Auth Service reads the token from this header.

## File Structure

```
gateway/
└── nginx.conf    # Main NGINX configuration
```

## NGINX Configuration Overview

### Rate Limiting Zone

```nginx
limit_req_zone $binary_remote_addr zone=api_limit:10m rate=10r/s;
```

- Zone size: 10MB (stores ~160,000 IP addresses)
- Rate: 10 requests/second per IP
- Burst: 20 requests (allows short traffic spikes)

### Upstream Services

```nginx
upstream auth_service    { server auth-service:3000; }
upstream user_service    { server user-service:3001; }
upstream product_service { server product-service:3002; }
upstream order_service   { server order-service:3003; }
upstream payment_service { server payment-service:3004; }
```

### Route Protection

| Route | Auth Required | Notes |
|---|---|---|
| `POST /auth/login` | ❌ | Public |
| `POST /auth/register` | ❌ | Public |
| `POST /auth/refresh` | ❌ | Public |
| `GET /products` | ❌ | Public |
| `GET /products/{id}` | ❌ | Public |
| `POST /products` | ✅ | ADMIN only (enforced at service level) |
| `GET /users/me` | ✅ | auth_request at gateway |
| `PUT /users/me` | ✅ | auth_request at gateway |
| `GET /orders/me` | ✅ | auth_request at gateway |
| `POST /orders` | ✅ | auth_request at gateway |
| `GET /payments/{orderId}` | ✅ | auth_request at gateway |
| `POST /payments` | ✅ | auth_request at gateway |
| `POST /payments/webhook` | ❌ | Called by Midtrans, not client |

### Internal Verify Endpoint

```nginx
location = /internal/verify {
    internal;  # not accessible from outside
    proxy_pass http://auth_service/auth/internal/verify;
    proxy_pass_request_body off;
    proxy_set_header Authorization $http_authorization;
    proxy_set_header X-Internal-Key "...";
}
```

`internal` directive ensures this location can only be called via `auth_request` — not directly by clients.

### Error Responses

All errors return JSON:

```json
{ "message": "Unauthorized" }   // 401
{ "message": "Forbidden" }      // 403
{ "message": "Too many requests" } // 429
```

## Note on Double Verification

Currently, token verification happens twice for protected service routes:

1. **At the gateway** — via `auth_request` to Auth Service
2. **At the service** — via `authMiddleware` calling Auth Service

This provides defense in depth (services remain secure even if accessed directly, bypassing the gateway) at the cost of an additional network call per request.

## Docker Compose Integration

```yaml
gateway:
  image: nginx:alpine
  container_name: gateway
  ports:
    - "8000:8000"
  volumes:
    - ./gateway/nginx.conf:/etc/nginx/nginx.conf:ro
  depends_on:
    - auth-service
    - user-service
    - product-service
    - order-service
    - payment-service
  networks:
    - ecommerce-net
```

The config file is mounted as read-only. To apply changes:

```bash
docker compose restart gateway
```

Or reload without downtime:

```bash
docker exec gateway nginx -s reload
```

## Local Development

For local development, individual services can be accessed directly via their own ports without going through the gateway:

```
Auth Service    → http://localhost:3000
User Service    → http://localhost:3001
Product Service → http://localhost:3002
Order Service   → http://localhost:3003
Payment Service → http://localhost:3004
Gateway         → http://localhost:8000
```

This is useful for debugging individual services without gateway interference.