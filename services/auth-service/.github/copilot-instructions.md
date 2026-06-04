<!-- Copilot coding agent instructions: AI-optimized, architecture-aware guidance. -->

# Copilot instructions for contributors and coding agents

## Overview

**Summary:** Auth-service is a Node.js + TypeScript microservice implementing authentication and user management. Single-service, ~small scope; source under `src/`, config and runtime files in repository root.

**Architecture:** Strict layered design: HTTP → Controllers → Services → Repository → Database.  
**Immutable:** `package.json` (packageManager version), `pnpm-lock.yaml`, `tsconfig.json` (strict mode), Dockerfile base image.

---

## Architecture & Layering Contract

**Dependency Direction (enforce strictly):**

```
HTTP Layer (Express routes)
    ↓
Controllers (request/response, param validation)
    ↓
Services (business logic, orchestration)
    ↓
Repository (query abstraction)
    ↓
Database (Postgres) / Cache (Redis)
```

**Direction rules:**

- Controllers may only depend on services and types.
- Services may only depend on repositories, configs, types, and utils.
- Repositories may only depend on database adapters and types.
- No circular dependencies. No upward dependencies (repositories must not call controllers).
- `src/middlewares/` provides cross-cutting concerns; used by HTTP layer only.
- `src/configs/` (db, redis, jwt) are singleton configurations; only dependency injection allowed.

**Module isolation:** Each module (`auth/`, `users/`) is self-contained; inter-module communication via explicit service calls only.

**Error Propagation Rules:**

- Services may throw only custom Error subclasses: `ValidationError`, `ConflictError`, `UnauthorizedError`.
- Controllers must not map HTTP status codes manually for business errors.
- Controllers should not wrap service calls in try/catch unless rethrowing.
- All errors must propagate to the global error-handling middleware.
- The global error middleware is the single source of HTTP status mapping.

**Error Class Pattern:**

```typescript
// src/errors/AppError.ts (base class)
export abstract class AppError extends Error {
  public readonly statusCode: number;
  constructor(message: string, statusCode: number) { ... }
}

// src/errors/conflict.error.ts (example)
export class ConflictError extends AppError {
  constructor(message: string) {
    super(message, 409);  // HTTP mapping defined at error creation
  }
}
```

**Database Constraint Mapping:**
Map Postgres constraint violations to domain errors in the service layer:

```typescript
// Example: auth.service.ts
try {
  const newUser = await createUser({ email, password, role });
  return newUser;
} catch (error: any) {
  if (error.code === "23505") {
    // Postgres unique constraint violation
    throw new ConflictError("Email already in use");
  }
  throw error; // Re-throw non-domain errors
}
```

---

## Configuration & Integration Patterns

**Configuration Singleton Pattern:**
All external resources (database, Redis, JWT) are initialized as singletons in `src/configs/`:

```typescript
// src/configs/jwt.ts - typed, environment-driven
const JWT_SECRET = process.env.JWT_SECRET!;
const EXPIRES_IN = (process.env.JWT_EXPIRES_IN ||
  "1h") as SignOptions["expiresIn"];

export function signToken(payload: JwtPayload) {
  return jwt.sign(payload, JWT_SECRET, { expiresIn: EXPIRES_IN });
}
```

Services and repositories import these directly; no dependency injection needed for configs.

**Request Augmentation in Middleware:**
The `authMiddleware` attaches user context to the Express request object:

```typescript
// src/middlewares/auth.middleware.ts
req.user = { userId, email, role }; // User identity
req.tokenPayload = payload; // Full JWT payload
req.token = token; // Raw token string (for logout)
```

Controllers access via `req.user!` (use non-null assertion after auth middleware) or `req.token!`.

**DTO Pattern (Request/Response):**
DTOs live in module-specific `.dto.ts` files. Fields like `role` are deliberately omitted from request DTOs:

```typescript
// src/modules/auth/auth.dto.ts
export interface RegisterRequestDto {
  email: string;
  password: string;
  // Note: role omitted; service layer always sets role = 'USER'
}

export interface RegisterResponseDto {
  token: string;
}
```

**Redis Integration Pattern:**

- **Token caching:** Store user data on successful login/register: `redis.set('user:${id}', JSON.stringify(user), 'EX', 3600)`
- **Token blacklisting:** Revoke tokens on logout: `redis.set('bl:${token}', '1', 'EX', ttl)`
- **Lookup:** Use `redis.get()` in middleware to check revocation status before accepting tokens

---

## TypeScript Safety Rules

- **Strict mode enabled:** Enforce `strict: true` in `tsconfig.json` (non-negotiable).
- **Explicit return types:** All functions must have explicit return type annotations; no implicit `any`.
- **No `any` type:** Use `unknown` and narrow types or explicit interfaces instead.
- **Type-safe configs:** All environment variables must be validated and typed at load time.
- **Error handling:** Use `Error` subclasses or union types; never throw strings or `any`.
- **Domain errors only:** Never use `new Error()` for business logic. Use domain-specific Error subclasses (e.g., ValidationError, ConflictError, UnauthorizedError).

---

## Deterministic CI Emulation (run locally before PR)

**Exact sequence (always in repository root):**

1. `pnpm install` → dependencies installed per `package.json` and registry.
2. `pnpm build` → TypeScript compilation to `dist/` (must succeed with zero errors).
3. `docker build -t auth-service .` → container image builds (validates Dockerfile and Node setup).

**If any step fails, do not proceed and do not open a PR.** Fix locally until all three succeed.

**Local Development Setup:**

```bash
# 1. Create .env from .env.example
cp .env.example .env

# 2. Set valid values
# DATABASE: postgres://user:pass@localhost:5432/auth_service
# REDIS: redis://localhost:6379
# JWT_SECRET: any string (e.g., 'dev-secret-key-change-in-prod')

# 3. Start dependencies (Docker recommended)
docker pull postgres:15
docker pull redis:7

# 4. Initialize database (schema must be pre-created in Postgres)
# See README.md for schema setup

# 5. Install and run
pnpm install
pnpm build
pnpm start

# Service runs on http://localhost:3000
# Health check: GET /health
```

---

## Common Task Workflows

**Adding a New Endpoint to Existing Module:**

1. Add route handler in `auth.routes.ts` with `router.post()` or `router.get()`
2. Create controller function in `auth.controller.ts` (receives `req, res`, calls service, responds)
3. Create service function in `auth.service.ts` (contains business logic, throws domain errors)
4. Add request/response DTOs to `auth.dto.ts` if needed (omit sensitive fields like passwords)
5. Run `pnpm build` to verify types; controller errors propagate automatically to middleware

**Adding a New Module:**

1. Create `src/modules/feature-name/` directory
2. Create: `feature.controller.ts`, `feature.service.ts`, `feature.routes.ts`, `feature.dto.ts`, `feature.types.ts`
3. Import routes in `src/app.ts`: `import featureRoutes from "./modules/feature-name/feature.routes"; app.use("/feature", featureRoutes);`
4. If accessing database: create repository in same module, e.g., `feature.repository.ts`
5. Update `.ai-context/change-history.md` with module creation details
6. Run full validation: `pnpm build && docker build -t auth-service .`

**Handling Database Operations:**

- All database queries live in repositories (`src/modules/*/repository.ts`)
- Repositories import singleton `pool` from `src/configs/db`
- Services call repositories; never access database directly
- Use parameterized queries: `pool.query("SELECT * FROM users WHERE id = $1", [id])`
- Let Postgres constraint violations (error.code === "23505") propagate to service for error mapping

---

## Immutable Areas (never change without justification)

- `package.json`: `packageManager` field (pnpm@10.28.2) and versions of core deps (express, pg, ioredis, jsonwebtoken, bcrypt).
- `pnpm-lock.yaml`: Never manually edit; regenerate only via `pnpm install` if dependencies are updated.
- `tsconfig.json`: `strict: true`, `target: ES2020`, `module: CommonJS` (matches Node 20 and build output).
- `Dockerfile`: Node 20 base image; `corepack enable` invocation.
- Repository structure: Do not move or rename `src/modules/*`, `src/configs/*`, `src/middlewares/`.

**Exception:** Documented architectural changes (e.g., adding a new module) require update to `.ai-context/change-history.md` and `.ai-context/architecture-decisions.md` before implemented.

---

## Search Minimization Guidance

**Trust this file and `.ai-context/` first.** Only search the repository when:

- This file or `.ai-context/` docs are incomplete or stale.
- You need specific implementation details in `src/modules/` (controller logic, service methods).
- You need to find all usages of a particular function or type across the codebase.

**Search paths (by task type):**

- Feature work: `src/modules/*` (self-contained by module).
- Configuration changes: `src/configs/*` and `src/index.ts`.
- Middleware/auth changes: `src/middlewares/*` and `src/app.ts`.
- Error patterns: `src/` and `.env.example`.

**Do not search if:** the answer is already documented in `.github/copilot-instructions.md`, `README.md`, or `.ai-context/`.

---

## Explicit Failure Mitigation

| Failure Mode                      | Cause                                                     | Mitigation                                                                                                                           |
| --------------------------------- | --------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------ |
| **Build fails (tsc errors)**      | Type errors, missing returns, any-types                   | Run `pnpm build` locally; fix errors before git push. Check `tsconfig.json` strict mode is enabled.                                  |
| **Install fails (pnpm error)**    | Lockfile stale, corepack mismatch                         | Use `pnpm install --frozen-lockfile` locally; check Node 20 installed. Regenerate lockfile only if deps change.                      |
| **Runtime fails (process crash)** | Missing env vars or database/Redis unavailable            | Set all vars from `.env.example`. For local dev, use Docker containers or stubs. Review `.env.example` if new vars are dependencies. |
| **Docker build fails**            | Node/pnpm version mismatch or dist/ missing               | Ensure `pnpm build` succeeds locally first. Verify Dockerfile Node 20 matches local Node version.                                    |
| **Circular dependency detected**  | Layering violation (service → controller, repo → service) | Refactor: move logic lower (to service/repo) or extract constants to `types/` or `utils/`. Use `tsc` circular dep warnings.          |

---

## Key Commands

| Task          | Command                          | Notes                                       |
| ------------- | -------------------------------- | ------------------------------------------- |
| Install deps  | `pnpm install`                   | Always first; adds to `pnpm-lock.yaml`.     |
| Build/compile | `pnpm build`                     | Must succeed; check `dist/` output.         |
| Run locally   | `pnpm start`                     | Requires `.env` setup (see `.env.example`). |
| Docker build  | `docker build -t auth-service .` | Matches CI; validates all layers.           |

---

## Project Layout

**Root critical files:**  
`package.json`, `pnpm-lock.yaml`, `tsconfig.json`, `Dockerfile`, `.env.example`, `README.md`, `.ai-context/`

**Source modules (`src/`):**

- `index.ts` — Boot process entry; initializes configs and starts Express server.
- `app.ts` — Express config (middleware, routes).
- `configs/` — Singletons: `db.ts`, `redis.ts`, `jwt.ts` (environment-driven).
- `modules/auth/` — Auth routes, controller, service, DTOs, types (self-contained).
- `modules/users/` — User model, repository, seed helper.
- `middlewares/` — Cross-cutting auth, error-handling.
- `types/express.d.ts` — Express type augmentation.

---

## AI Agent Behavior (critical for automation)

1. **Before any structural change:** Consult `.ai-context/` (read `architecture-decisions.md` and `change-history.md`).
2. **Do not repeat rejected patterns:** Check `change-history.md` for "Result: Rejected" entries.
3. **After architectural change:** Update `.ai-context/change-history.md` with:
   - Date and change summary
   - Reason for change
   - Files modified (paths)
   - Validation step (which CI command validates this)
   - Result (success or failure)
4. **Small, focused PRs:** One architectural change per PR; document in change-history.md.
5. **Validation before submit:** Run full CI sequence (pnpm install → pnpm build → docker build).

**Change History Entry Template:**

```markdown
## [YYYY-MM-DD] Change Summary

**Type:** (Feature | Fix | Refactor)  
**Reason:** Why this change was necessary  
**Files Modified:**

- src/path/file.ts
- src/another/file.ts

**Validation:** `pnpm build` succeeds, no type errors  
**Result:** Success | Rejected (reason)
```

---

## AI Code Integrity Rules

If a required function, repository method, or utility does not exist:

- Search the module for an existing pattern first.
- If missing, propose creating the function in the correct layer.
- Follow existing naming conventions.
- Do not duplicate logic across layers.
- Ensure return types are explicit.

---

## Validation Checklist Before Finalizing Changes

Before submitting a PR, verify:

**Architecture Compliance:**

- ✅ No backward dependencies (services don't call controllers, repos don't call services)
- ✅ No circular dependencies (check `pnpm build` output for tsc warnings)
- ✅ All database access goes through repositories only
- ✅ All business logic lives in services, not controllers or repositories

**Type Safety:**

- ✅ All functions have explicit return type annotations
- ✅ No `any` types; use `unknown` with type narrowing
- ✅ `pnpm build` succeeds with zero TypeScript errors
- ✅ No type assertions (`as Type`) unless unavoidable (e.g., JWT payload narrowing)

**Error Handling:**

- ✅ Services throw only custom Error subclasses (`ValidationError`, `ConflictError`, `UnauthorizedError`)
- ✅ Controllers do not manually catch and map errors (let middleware handle)
- ✅ Database constraint violations are caught and mapped to domain errors in services

**Code Quality:**

- ✅ DTOs omit sensitive fields (passwords, secrets)
- ✅ Request DTOs exclude immutable fields (role defaults to 'USER', timestamps auto-set)
- ✅ All external configs (db, redis, jwt) imported from `src/configs/` only
- ✅ Parameterized queries in repositories (no string interpolation of values)

**Build & Deploy Readiness:**

- ✅ `pnpm install` succeeds
- ✅ `pnpm build` produces `dist/` with zero errors
- ✅ `docker build -t auth-service .` succeeds

---

This file is authoritative. Stale entries should be updated as part of your change and validated against the commands above. If `.ai-context/` files are missing, create them immediately (templates in `README.md`). If you detect architectural drift, reconcile it and log the change in `change-history.md`.

---

## Finalization Protocol

Before finalizing any structural change,
re-evaluate against:

- Architecture contract
- TypeScript rules
- Immutable areas
- Change history
