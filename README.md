# Role-Based Auth API — Laravel for Go

The same API as the Spring Boot / Django / Rust / Laravel-for-Rust versions — token auth, roles,
permissions, users CRUD, API docs — built with **[Laravel for Go](https://laravel.com/go)**
(`go.laravel.com`, 0.x beta) and organised as **Controller → Service → Repository → Model**.

> **Verified:** 22 feature tests against real PostgreSQL, plus a live run of the binary
> (`migrate` → `db:seed` → `serve` → login, paginated lists, validation / 404 / 405 bodies, security headers,
> Swagger UI). Tested against framework **v0.4.0** (the version the official starter pins) and the `0.x` branch
> head; it also builds against **v0.7.0**. Laravel for Go needs **Go 1.27**; I built Go 1.27.5 from source to
> test. The framework is **0.x beta**: expect breaking changes between releases.

## Quick start

```bash
cp .env.example .env              # set DATABASE_URL
createdb role_auth
go run . key:generate             # writes APP_KEY into .env
go run . migrate                  # schema
go run . db:seed                  # permissions, ROLE_ADMIN, ROLE_USER, admin account
go run . serve                    # http://127.0.0.1:8000
go test ./tests/...               # each test runs in its own rolled-back database
```

* Swagger UI: `http://localhost:8000/api/docs` (set `DOCS_ENABLED=true`; **off by default**)
* Default admin: `admin@example.com` / `Admin@12345` (refused when `APP_ENV=production`; set `SEED_ADMIN_PASSWORD`)
* Housekeeping: `go run . tokens:purge` (scheduled daily; run `schedule:work`, or a per-minute cron entry for `schedule:run`)

## Architecture: Controller → Service → Repository → Model

```
Request ─► Controller ─► Service ─► Repository ─► Model ─► PostgreSQL
              │             │            │
        (HTTP only)   (business rules) (all queries)
              ▼
        Resource + response envelope + enums.Message
```

| Layer | Path | Responsibility |
|---|---|---|
| Controller | `controllers/*_controller.go` | Validates (`r.Validate[Form]()`), authorises, calls **one** service method, wraps the result in a Resource and the envelope. No rules, no queries |
| Form request | `requests/` | Validation rules + `Authorize` (policy check that runs **before** validation: 403 before any field/uniqueness probing) |
| Service | `services/*_service.go` | Business logic: lockout, token rotation / reuse detection, protected built-in roles, "can't delete yourself", transactions |
| Repository | `repositories/*_repository.go` | The **only** place that builds queries or calls `model.*` functions. Returns models |
| Model | `models/` | Plain structs (UUIDv7 keys, relations by tag) + tiny domain helpers (`CanAuthenticate`, `IsSystem`) |
| Resource | `resources/` | Exact JSON shape of each model; models are never serialised directly |
| Messages | `enums/message.go` | **Every** response/error message is a constant of `enums.Message` — no string literals in controllers or services |
| Envelope | `response/` | `OK / Created / Message / Paginated / Failure`, and `RenderError`, which puts *every* error (validation, 401/403/404/405/429/500) in the same envelope |
| Policies | `policies/` | Permission-backed abilities, read from the database on every check |
| Guard | `guards/api_token.go` | Stateless bearer-token authentication |

`services/services.go` is also the framework's dependency container (`laravel.BuildServices(services.New)`):
it is the single composition root where repositories are wired into services, and handlers fetch them with
`services.From(r)`.

## Response format

Every response — success or failure — has the same envelope, and `status_code` always equals the HTTP status:

```json
{
  "status_code": 200,
  "message": "Roles retrieved successfully.",
  "data": {
    "result": [ { "id": "…", "name": "ROLE_ADMIN", "permissions": ["users:read", "…"] } ],
    "pagination": { "current_page": 1, "per_page": 20, "total": 2, "last_page": 1,
                    "has_more_pages": false }
  }
}
```

* `data.result` — the payload (object, array for lists, or `null` for deletes / logout / errors)
* `data.pagination` — lists only (`?page=1&size=20`, size clamped to 100)
* `data.errors` — `422` only: `{ "field": ["message", …] }`

Adding a message = add a constant to `enums.Message`; nothing else changes.

## Security design

| Concern | Implementation |
|---|---|
| Passwords | Framework bcrypt (`BCRYPT_ROUNDS`, default 12; ≤72 bytes); policy 8+ chars, mixed case, a digit; hashes never serialised |
| Access tokens | 256-bit CSPRNG opaque tokens, **only the SHA-256 is stored**, 15-minute expiry, resolved by the `APIToken` guard |
| Refresh tokens | Single-use rotation; the old token is spent by a conditional `UPDATE` (a race has exactly one winner); **replaying a spent token revokes the whole family** and all access tokens |
| Authorization | Policies check permissions in the database on every request — role changes and disabling apply immediately |
| Account state | Disabled/locked accounts can't authenticate; disabling, locking, password change and refresh-reuse end all sessions |
| Brute force | Per-account lockout (5 failures → 15 min; atomic counter) + per-client throttle (10/min on credential endpoints, 120/min elsewhere); during a lockout even the correct password gets the generic 401 |
| Enumeration | Identical 401 for wrong email / password; a hash is computed for unknown emails to even out timing; UUIDv7 ids |
| Least privilege | `ROLE_USER` has **no** management permissions; built-in roles/permissions can't be renamed or deleted; admins can't delete/disable themselves |
| Hardening | `nosniff`, `X-Frame-Options: DENY`, `no-referrer`, `no-store`, CSP `default-src 'none'` (the docs page gets a narrowly widened CSP), `WWW-Authenticate` on 401, docs disabled by default |
| ACID | multi-step writes run in `db.Transaction`; DB `UNIQUE` / `FOREIGN KEY` constraints are the final guard |

## Endpoints (all under `/api/v1`)

| Method | Path | Requires |
|---|---|---|
| POST | `/auth/register` `/auth/login` `/auth/refresh-token` `/auth/logout` | public (throttled) |
| GET / POST | `/auth/me` / `/auth/change-password` | access token |
| GET, POST | `/users` | `users:read` / `users:create` |
| GET, PUT, DELETE | `/users/{user}` | `users:read` / `update` / `delete` |
| PATCH | `/users/{user}/roles` | `users:update` |
| GET, POST · GET, PUT, DELETE · PATCH `/{role}/permissions` | `/roles…` | `roles:*` |
| GET, POST · GET, PUT, DELETE | `/permissions…` | `permissions:*` |
| GET | `/up` (root) | health check |

## Notes

* The OpenAPI spec (`docs/openapi.yaml`, embedded in the binary) is written by hand — the framework has no
  generator. Keep it in sync when you add routes.
* Production checklist: `APP_ENV=production`, strong `SEED_ADMIN_PASSWORD`, `CACHE_STORE=redis`, HTTPS only,
  leave `DOCS_ENABLED` unset.
* The envelope matches the Laravel-for-Rust v2 version: `{status_code, message, data.result}`.
