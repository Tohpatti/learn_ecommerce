# Auth Service

A lightweight Node.js + TypeScript microservice for authentication and authorization. Provides JWT-based auth with refresh token support, secure password hashing, role-based access control, and session management via Redis.

## Tech Stack

- **Runtime:** Node.js 20 (Alpine)
- **Framework:** Express 5.x
- **Language:** TypeScript 5.x (strict mode)
- **Database:** PostgreSQL (pg driver)
- **Cache:** Redis (ioredis)
- **Auth:** JWT (jsonwebtoken) + bcrypt
- **Package Manager:** pnpm 10.28.2

## Features

- **Register** — email validation, password hashing, duplicate protection
- **Login** — credential verification, issues access token + refresh token
- **Logout** — blacklists access token, invalidates refresh token
- **GET /me** — returns authenticated user profile from database
- **Refresh Token** — issues new access token using valid refresh token
- **RBAC** — role-based access control via composable `authorize` middleware

## High-Level Architecture

```
┌─────────────────────────────────────────┐
│  Client Requests (HTTP)                 │
└────────────────┬────────────────────────┘
                 ↓
┌─────────────────────────────────────────┐
│  Express Middleware & Routes            │
│  (express.json, auth validation)        │
└────────────────┬────────────────────────┘
                 ↓
┌─────────────────────────────────────────┐
│  Controllers         (auth.controller)  │
│  - Request parsing                      │
│  - Parameter validation                 │
│  - Response formatting                  │
└────────────────┬────────────────────────┘
                 ↓
┌─────────────────────────────────────────┐
│  Services            (auth.service)     │
│  - Business logic                       │
│  - Orchestration (JWT, bcrypt)          │
│  - Cross-module coordination            │
└────────────────┬────────────────────────┘
                 ↓
┌─────────────────────────────────────────┐
│  Repositories        (user.repository)  │
│  - Query abstraction                    │
│  - Postgres adapter                     │
└────────────────┬────────────────────────┘
                 ↓
┌─────────────────────────────────────────┐
│  Data Layer                             │
│  - PostgreSQL (primary store)           │
│  - Redis (token blacklist, refresh      │
│           tokens, user cache)           │
└─────────────────────────────────────────┘
```

### Layered Architecture

Strict 5-layer design enforces unidirectional dependencies:

```
HTTP Layer
    ↓ (depends on)
Controllers
    ↓
Services
    ↓
Repositories
    ↓
Database / Redis
```

**No upward or circular dependencies.** Repositories must not call services; services must not reference controllers.

### Dependency Direction Rules

| Layer        | May Depend On                       | Must Not Depend On      |
| ------------ | ----------------------------------- | ----------------------- |
| Controllers  | Services, types                     | Repositories, database  |
| Services     | Repositories, configs, types, utils | Controllers, HTTP layer |
| Repositories | Database adapters, types            | Services, controllers   |
| Middlewares  | Configs, types                      | Services (call via DI)  |

## API Endpoints

Base path: `/auth`

### Public Endpoints

#### `POST /auth/register`

Register a new user account.

**Request body:**

```json
{
  "email": "user@example.com",
  "password": "yourpassword"
}
```

**Response `201`:**

```json
{
  "token": "<accessToken>"
}
```

---

#### `POST /auth/login`

Authenticate and receive access + refresh tokens.

**Request body:**

```json
{
  "email": "user@example.com",
  "password": "yourpassword"
}
```

**Response `200`:**

```json
{
  "accessToken": "<accessToken>",
  "refreshToken": "<refreshToken>"
}
```

---

#### `POST /auth/refresh`

Issue a new access token using a valid refresh token.

**Request body:**

```json
{
  "refreshToken": "<refreshToken>"
}
```

**Response `200`:**

```json
{
  "accessToken": "<newAccessToken>"
}
```

---

### Protected Endpoints

All protected endpoints require:

```
Authorization: Bearer <accessToken>
```

#### `GET /auth/me`

Returns the authenticated user's profile.

**Response `200`:**

```json
{
  "id": "uuid",
  "email": "user@example.com",
  "role": "USER",
  "createdAt": "2024-01-01T00:00:00.000Z"
}
```

---

#### `POST /auth/logout`

Invalidates the current access token and refresh token.

**Response `200`:**

```json
{
  "message": "Logged out successfully"
}
```

---

### RBAC — Role-Based Access Control

Protected routes can restrict access by role using the `authorize` middleware:

```typescript
import { authorize } from "../middlewares/authorize.middleware";

// Only ADMIN can access
router.delete("/users/:id", authMiddleware, authorize(["ADMIN"]), handler);

// ADMIN and MANAGER can access
router.get(
  "/reports",
  authMiddleware,
  authorize(["ADMIN", "MANAGER"]),
  handler,
);
```

Returns `403 Forbidden` if the authenticated user's role is not in the allowed list.

Available roles: `USER`, `ADMIN`

---

## Module Structure

```
src/
├── app.ts                        # Express configuration
├── index.ts                      # Boot entry point
├── configs/                      # Configuration (singletons)
│   ├── db.ts                     # Postgres connection + initDb
│   ├── redis.ts                  # Redis connection
│   └── jwt.ts                    # JWT sign & verify helpers
├── modules/                      # Self-contained feature modules
│   ├── auth/                     # Authentication feature
│   │   ├── auth.controller.ts
│   │   ├── auth.service.ts
│   │   ├── auth.routes.ts
│   │   ├── auth.dto.ts           # Request/response schemas
│   │   └── auth.types.ts         # Auth-specific types
│   └── users/                    # User data access
│       ├── user.model.ts         # Entity definition
│       ├── user.repository.ts
│       └── user.seed.ts          # Test data (dev only)
├── middlewares/                  # Cross-cutting concerns
│   ├── auth.middleware.ts        # JWT validation + blacklist check
│   ├── authorize.middleware.ts   # Role-based access control
│   └── error.middleware.ts       # Global error handler
├── errors/                       # Custom error classes
│   └── index.ts                  # UnauthorizedError, ValidationError, etc.
├── types/                        # Global types
│   └── express.d.ts              # Express request augmentation
└── utils/                        # Shared helpers
    └── validators/
        └── email.ts              # Email validation utility
```

## Redis Key Structure

| Key             | TTL                      | Purpose                |
| --------------- | ------------------------ | ---------------------- |
| `bl:<token>`    | Remaining token lifetime | Access token blacklist |
| `rt:<userId>`   | 7 days                   | Refresh token store    |
| `user:<userId>` | 1 hour                   | User profile cache     |

## Environment Setup

### Prerequisites

- Node.js 20+ (LTS)
- pnpm 10.28.2
- PostgreSQL 16 (running locally or via Docker)
- Redis 7 (running locally or via Docker)

### Install Dependencies

```bash
pnpm install
```

### Environment Variables

Create a `.env` file for local development:

```env
NODE_ENV=development
PORT=3000

DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=auth_service

REDIS_HOST=localhost
REDIS_PORT=6379

JWT_SECRET=your-secret-key-change-this
JWT_EXPIRES_IN=15m
JWT_REFRESH_EXPIRES_IN=7d

BCRYPT_ROUNDS=10
```

For Docker, a separate `.env.docker` is used at the project root with `DB_HOST=postgres` and `REDIS_HOST=redis` to resolve container names within the Docker network.

## Build, Run & Validate

### Development (Local)

Run infrastructure only via Docker, then start the service locally with hot reload:

```bash
# Start postgres and redis only
docker compose up postgres redis -d

# Start service locally with auto-reload
pnpm dev
```

### Build (Compile TypeScript)

```bash
pnpm build
```

Outputs compiled JavaScript to `dist/`. Must succeed with zero errors before running or opening PRs.

### Run Compiled Output

```bash
pnpm start
```

Server starts on `PORT` (default 3000). Health check: `GET /health`

### Validate Locally (CI Emulation)

```bash
# 1. Install dependencies
pnpm install

# 2. Build/compile
pnpm build

# 3. Build Docker image
docker build -t auth-service .
```

**If any step fails, do not submit a PR.** Fix locally until all three succeed.

## Docker

### Run All Services

```bash
docker compose up --build -d
```

### Build Image Only

```bash
docker build -t auth-service .
```

### Run Container Standalone

```bash
docker run -p 3000:3000 \
  -e DB_HOST=localhost \
  -e DB_PORT=5432 \
  -e DB_USER=postgres \
  -e DB_PASSWORD=postgres \
  -e DB_NAME=auth_service \
  -e REDIS_HOST=localhost \
  -e REDIS_PORT=6379 \
  -e JWT_SECRET=your-secret \
  -e JWT_EXPIRES_IN=15m \
  -e JWT_REFRESH_EXPIRES_IN=7d \
  auth-service
```

Health check: `curl localhost:3000/health`

## TypeScript & Code Quality

- **Strict mode enabled** (`tsconfig.json`)
- **No `any` types** (use `unknown` or explicit interfaces)
- **Explicit return types** (all functions)
- **Type-safe configs** (environment variables validated at load)
- **Error handling** (Error subclasses; never throw strings)

## Contributing

1. Read [`.github/copilot-instructions.md`](.github/copilot-instructions.md) for architecture rules, immutable areas, and CI sequence.
2. Read [`.ai-context/`](.ai-context/) for architectural decisions and change history.
3. Make small, focused changes. Update `.ai-context/change-history.md` for structural changes.
4. Run validation locally (pnpm install → pnpm build → docker build).
5. Open a PR with clear description.

## Support

For architectural questions, see `.ai-context/architecture-decisions.md`.  
For change history and rationale, see `.ai-context/change-history.md`.
