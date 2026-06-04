# User Service

A lightweight Node.js + TypeScript microservice for user profile management. Handles profile creation and updates for authenticated users, with token verification delegated to the Auth Service.

## Tech Stack

- **Runtime:** Node.js 20 (Alpine)
- **Framework:** Hono
- **Language:** TypeScript 5.x (strict mode)
- **Database:** PostgreSQL (pg driver)
- **Migration:** node-pg-migrate
- **Auth:** Token introspection via Auth Service

## Features

- **GET /users/me** — get authenticated user profile (auto-creates if not exists)
- **PUT /users/me** — partially update user profile

## High-Level Architecture

```
┌─────────────────────────────────────────┐
│  Client Requests (HTTP)                 │
└────────────────┬────────────────────────┘
                 ↓
┌─────────────────────────────────────────┐
│  Hono Router & Middleware               │
│  (Logger, Auth)                         │
└────────────────┬────────────────────────┘
                 ↓
┌─────────────────────────────────────────┐
│  Controllers          (profile.controller) │
│  - Request parsing                      │
│  - Response formatting                  │
└────────────────┬────────────────────────┘
                 ↓
┌─────────────────────────────────────────┐
│  Services             (profile.service) │
│  - Business logic                       │
│  - Upsert on first access               │
└────────────────┬────────────────────────┘
                 ↓
┌─────────────────────────────────────────┐
│  Repository        (profile.repository) │
│  - Query abstraction                    │
│  - PostgreSQL adapter                   │
└────────────────┬────────────────────────┘
                 ↓
┌─────────────────────────────────────────┐
│  Data Layer                             │
│  - PostgreSQL (primary store)           │
└─────────────────────────────────────────┘
```

### Auth Flow (Service-to-Service)

All endpoints verify tokens by calling Auth Service internally:

```
Client → User Service (GET /users/me)
              └─→ POST Auth Service /auth/internal/verify
                        └─→ valid? → proceed
                        └─→ invalid? → 401
```

## Module Structure

```
user-service/
├── src/
│   ├── app.ts                      # Hono app configuration
│   ├── index.ts                    # Boot entry point
│   ├── configs/
│   │   ├── db.ts                   # PostgreSQL connection
│   │   └── auth.ts                 # Auth Service config
│   ├── modules/
│   │   └── profiles/
│   │       ├── profile.controller.ts
│   │       ├── profile.service.ts
│   │       ├── profile.routes.ts
│   │       ├── profile.dto.ts
│   │       └── profile.model.ts
│   ├── middlewares/
│   │   └── auth.middleware.ts      # Token verification via Auth Service
│   └── errors/
│       └── index.ts                # Custom error classes
├── migrations/                     # node-pg-migrate SQL migrations
├── package.json
├── tsconfig.json
└── Dockerfile
```

## API Endpoints

Base path: `/users`

All endpoints require:
```
Authorization: Bearer <accessToken>
```

### `GET /users/me`

Returns the authenticated user's profile. Auto-creates an empty profile on first access.

**Response `200`:**
```json
{
  "id": "uuid",
  "userId": "uuid",
  "name": "John Doe",
  "bio": "Software Engineer",
  "avatarUrl": null,
  "phone": null,
  "createdAt": "2024-01-01T00:00:00.000Z",
  "updatedAt": "2024-01-01T00:00:00.000Z"
}
```

---

### `PUT /users/me`

Partially updates the authenticated user's profile. Only provided fields are updated — omitted fields retain their current values.

**Request body (all fields optional):**
```json
{
  "name": "John Doe",
  "bio": "Software Engineer",
  "avatarUrl": "https://example.com/avatar.jpg",
  "phone": "+62812345678"
}
```

**Response `200`:** Updated profile object.

---

## Database Schema

```sql
CREATE TABLE profiles (
  id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id    UUID UNIQUE NOT NULL,
  name       TEXT,
  bio        TEXT,
  avatar_url TEXT,
  phone      TEXT,
  created_at TIMESTAMP DEFAULT NOW(),
  updated_at TIMESTAMP DEFAULT NOW()
);
```

`user_id` is a logical reference to the `users` table in Auth Service — not a foreign key at the database level, since they live in separate databases.

## Environment Setup

### Prerequisites

- Node.js 20+
- pnpm 10+
- PostgreSQL 16
- Auth Service running and accessible

### Environment Variables

Create a `.env` file for local development:

```env
NODE_ENV=development
PORT=3001

DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=user_service

DATABASE_URL=postgresql://postgres:postgres@localhost:5432/user_service

AUTH_SERVICE_URL=http://localhost:3000
INTERNAL_API_KEY=your-internal-api-key
```

For Docker, a separate `.env.user.docker` is used at the project root with `DB_HOST=postgres` and `AUTH_SERVICE_URL=http://auth-service:3000`.

## Build, Run & Validate

### Development (Local)

```bash
# Install dependencies
pnpm install

# Start infrastructure
docker compose up postgres -d

# Create database (first time only)
docker exec postgres psql -U postgres -c "CREATE DATABASE user_service;"

# Run migrations
pnpm migrate:up

# Start with hot reload
pnpm dev
```

### Migration Commands

```bash
pnpm migrate:up       # run all pending migrations
pnpm migrate:down     # rollback last migration
pnpm migrate:create   # create new migration file
```

### Build & Run

```bash
pnpm build   # compile TypeScript to dist/
pnpm start   # run compiled output
```

Health check: `GET /health`

## Docker

```bash
# Run all services
docker compose up --build -d

# Create database (first time only)
docker exec postgres psql -U postgres -c "CREATE DATABASE user_service;"

# Run migrations
pnpm migrate:up
```