# Adding APIs and features (step-by-step)

This guide is for developers who need to **change an existing HTTP API**, **add endpoints on current entities**, or **introduce a new domain entity** from scratch. Follow the layers in order so dependencies stay correct.

## 1. How the codebase is organized (clean architecture)

Dependencies must point **inward**:

| Layer | Path | May import |
|--------|------|------------|
| **Domain** | `internal/domain/entity`, `internal/domain/ports` | Standard library only (no application, infrastructure, or delivery). |
| **Application** | `internal/application`, `internal/application/dto`, `internal/application/port` | `domain` (+ `application/port` for interfaces). **Not** `infrastructure` or `delivery`. |
| **Infrastructure** | `internal/infrastructure/*`, `internal/config` | `domain`, `application/port` (to implement ports), third-party libs (GORM, JWT). |
| **Delivery (HTTP)** | `internal/delivery/http` | `application`, `application/port`, `domain` (e.g. roles), `config` types in `Deps`. |

**Composition root:** `cmd/api/main.go` wires config, database, repositories, services, and `httpapi.Register`.

---

## 2. Changing an existing API (same resource, different behavior or contract)

Use this when the **entity and persistence** already exist; you only adjust HTTP shape or business rules.

### Step 1 — Decide what changes

- **Request/response JSON only** → start in DTOs and handlers.
- **Business rules** → change the **application service** (and domain entity methods if invariants change).
- **Query/filter or new DB access** → extend **domain port** + **infrastructure repository**.

### Step 2 — Update DTOs (if the API shape changes)

- File: `internal/application/dto/<feature>_dto.go` (or the relevant DTO file).
- Add or adjust struct fields and `validate` tags where used with `c.Bind` + `c.Validate`.

### Step 3 — Update the application service

- File: `internal/application/<feature>_service.go`.
- Implement new logic using **ports** (`internal/domain/ports`), not GORM directly.

### Step 4 — Extend the repository (only if persistence changes)

- **Port:** `internal/domain/ports/<entity>_repository.go` — add method signatures or filter structs.
- **Implementation:** `internal/infrastructure/repository/<entity>_repository.go` — implement with GORM.

### Step 5 — Update the HTTP handler

- File: `internal/delivery/http/handler/<feature>_handler.go`.
- Bind request, validate, call service, return JSON or `handler.JSONPaginated` / `handler.JSONError` patterns consistent with peers.

### Step 6 — Register or adjust the route

- File: `internal/delivery/http/router.go`.
- Add or change `e.GET` / `e.POST` / … and apply `echomw.JWT` / `echomw.RequireRole` like similar routes.

### Step 7 — Verify

- Run: `make test` (or `go test ./...`).
- If you added integration-sensitive behavior: `make test-integration` (Docker required).

---

## 3. Adding a **new** API for an **existing** entity (new endpoint, same tables)

Example: “Admin export hotels as CSV” — still `Hotel`, new route.

### Step 1 — Domain

- If you only need fields already on `entity.Hotel`, **no entity change**.
- If you add **invariants** (new validation), update `internal/domain/entity/hotel.go` (or the right entity file).

### Step 2 — Port and repository (if you need a new query)

- Add the method to `internal/domain/ports/hotel_repository.go` (or the right port file).
- Implement it in `internal/infrastructure/repository/hotel_repository.go`.

### Step 3 — Application service

- Extend `internal/application/hotel_service.go` (or add a focused method) using the port.

### Step 4 — DTOs

- Add request/response types in `internal/application/dto/hotel_dto.go` if the HTTP contract is new.

### Step 5 — Handler + router

- Add handler method in `internal/delivery/http/handler/hotel_handler.go` (or a new handler file if the surface is large).
- Register the route in `internal/delivery/http/router.go` under the correct group (public vs `jwtMw` vs admin).

### Step 6 — Tests and manual check

- Add or extend unit tests (application layer with `tests/mocks`, or handler tests if you introduce them).
- `curl` or REST client against `/api/v1/...`.

---

## 4. Creating a **new entity** from scratch (full vertical slice)

Example: adding `Review` for hotels.

### Step 1 — Domain entity

1. Create `internal/domain/entity/review.go` with:
   - struct + GORM tags,
   - `TableName`,
   - constructors / `Validate` if you use that pattern,
   - relationships (`HotelID`, etc.) consistent with existing entities.
2. If `Review` belongs to `Hotel`, ensure `entity.Hotel` is updated only if you need reverse navigation (optional).

### Step 2 — Migration (AutoMigrate)

1. Open `internal/infrastructure/database/postgres.go`.
2. Add `&entity.Review{}` to `AutoMigrate(...)` so the table is created.

### Step 3 — Domain port

1. Create `internal/domain/ports/review_repository.go` with `ReviewRepository` interface (CRUD/search as needed).
2. Define filter structs here if queries are non-trivial.

### Step 4 — Infrastructure repository

1. Create `internal/infrastructure/repository/review_repository.go` (`package repository`).
2. Implement `ports.ReviewRepository` with GORM (follow `hotel_repository.go` patterns and `internal/shared/apperrors` for errors).

### Step 5 — Application layer

1. Add DTOs in `internal/application/dto/review_dto.go`.
2. Add `internal/application/review_service.go` with dependencies on `ports.ReviewRepository` (and other ports if needed).

### Step 6 — HTTP delivery

1. Add `internal/delivery/http/handler/review_handler.go`.
2. In `internal/delivery/http/router.go`:
   - Add `Reviews *application.ReviewService` to `Deps`.
   - Register routes on `v1` or `admin` groups as appropriate.

### Step 7 — Wire dependencies in `cmd/api/main.go`

1. `reviewRepo := infrarepo.NewReviewRepository(gormDB)`
2. `reviewSvc := application.NewReviewService(reviewRepo, ...)` 
3. Pass `Reviews: reviewSvc` into `httpapi.Deps`.

### Step 8 — Mocks and tests

1. Add `tests/mocks/review_repository_mock.go` mirroring other mocks.
2. Add application unit tests if the logic is non-trivial.
3. Optional: extend `tests/integration/` for an end-to-end flow involving the new entity.

### Step 9 — Run checks

- `make test`
- `make build` (api Docker image)
- Start API with Postgres (`make up`) and hit the new routes.

---

## 5. Changing authentication or cross-cutting concerns

- **JWT claims / token lifetime:** `internal/application/port/token.go`, `internal/infrastructure/jwt/provider.go`, `internal/config` for secrets/TTL.
- **Who can call an endpoint:** `internal/delivery/http/middleware/role.go` and route groups in `router.go`.
- **Global JSON errors:** `internal/delivery/http/router.go` (`HTTPErrorHandler`) and `internal/delivery/http/handler/response.go` (`JSONError`).

---

## 6. Quick checklist (copy-paste for PRs)

- [ ] Domain rules live in `entity` / ports, not in Echo handlers.
- [ ] Handlers are thin: bind → validate → service → JSON.
- [ ] New persistence: port + `infrastructure/repository` + `AutoMigrate`.
- [ ] `cmd/api/main.go` and `httpapi.Deps` updated for new services.
- [ ] Routes registered with correct middleware (public / JWT / admin).
- [ ] `go test ./...` passes (and integration tests if you touch booking/DB flows).

---

## 7. Useful commands

| Command | Purpose |
|---------|---------|
| `make up` | API + Postgres via Compose (detached). |
| `make build` | Build api image only. |
| `make test` | Unit tests (Go inside Compose `tools` profile). |
| `make test-integration` | Integration tests (tools container + host Docker socket). |

Base URL for v1 APIs: `/api/v1` (see `router.go`).
