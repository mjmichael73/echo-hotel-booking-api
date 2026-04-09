# Echo Hotel Booking API

REST API for **hotel search**, **room listings and availability**, **customer bookings**, and **admin management** of hotels and rooms. Built with [Echo v5](https://github.com/labstack/echo), PostgreSQL (GORM), and JWT-based auth.

## Features

- Public hotel search and room discovery (`/api/v1/hotels`, availability endpoints).
- Customer signup/login and authenticated booking CRUD (`Authorization: Bearer …`).
- Admin routes for hotels, rooms, and booking oversight (role-guarded).
- OpenAPI/Swagger UI at `/swagger/*`.
- Docker Compose stack (API + Postgres) and seed data including a default admin user.

## Tech stack

| Area | Choice |
|------|--------|
| Language | Go 1.25 |
| HTTP | Echo v5 |
| Database | PostgreSQL 16, GORM |
| Auth | JWT (`golang-jwt/jwt/v5`), bcrypt passwords |
| Validation | `go-playground/validator` |
| API docs | Swag (`swaggo/swag`) |
| Tests | `testify`; integration tests via Testcontainers |

## Architecture

The codebase follows **clean / hexagonal-style layering**: dependencies point **inward** toward the domain. HTTP and infrastructure plug into **ports** (interfaces) defined next to the domain.

```mermaid
flowchart TB
  subgraph delivery [Delivery HTTP]
    Router[router.go + handlers]
    MW[middleware JWT / roles]
  end
  subgraph application [Application]
    SVC[services]
    DTO[DTOs + validation tags]
  end
  subgraph domain [Domain]
    ENT[entities]
    PORTS[repository ports]
  end
  subgraph infra [Infrastructure]
    REPO[GORM repositories]
    JWT[JWT provider]
    DB[(PostgreSQL)]
  end
  Router --> SVC
  MW --> Router
  SVC --> PORTS
  SVC --> ENT
  REPO --> PORTS
  REPO --> DB
  JWT --> SVC
```

| Layer | Location | Role |
|--------|-----------|------|
| **Domain** | `internal/domain/entity`, `internal/domain/ports` | Entities and repository contracts; no framework imports. |
| **Application** | `internal/application`, `internal/application/dto`, `internal/application/port` | Use cases, DTOs, token port; depends only on domain (and small app ports). |
| **Infrastructure** | `internal/infrastructure/*`, `internal/config` | GORM, JWT implementation, DB bootstrap, seeding. |
| **HTTP delivery** | `internal/delivery/http` | Echo routes, handlers, middleware, global error handling. |

**Composition root:** `cmd/api/main.go` loads config, connects the DB, runs AutoMigrate and the seeder, constructs repositories and services, then calls `httpapi.Register`.

For step-by-step guidance when adding endpoints or new entities, see **[Adding APIs and features](docs/ADDING_APIS_AND_FEATURES.md)**.

## Prerequisites

- **Docker** and **Docker Compose** (recommended for run and tests).
- For integration tests via `make test-integration`, the host must expose the Docker socket to the tools container (the Makefile mounts `/var/run/docker.sock`).

## Quick start (Docker Compose)

```bash
git clone https://github.com/mjmichael73/echo-hotel-booking-api.git
cd echo-hotel-booking-api
make up
```

- API: `http://localhost:8080`
- Swagger UI: `http://localhost:8080/swagger/index.html`
- Base path for versioned routes: `/api/v1`

Default admin credentials are set in Compose (see `docker-compose.yml`: `ADMIN_EMAIL`, `ADMIN_PASSWORD`). Change them for anything beyond local dev.

### Run tests and tooling (Compose `tools` profile)

The Makefile runs Go inside a `golang:alpine` service so you do not need a local Go toolchain:

```bash
make test              # unit tests: go test ./...
make test-integration  # integration tests (Docker socket; ephemeral Postgres)
make swagger           # regenerate docs/swagger from annotations in cmd/api
make fmt vet tidy
```

Stop the stack (optionally remove named volumes):

```bash
make down
make clean   # down + remove volumes (DB data, Go caches in Compose)
```

## Configuration

Environment variables are documented in [`.env.example`](.env.example). [`internal/config`](internal/config/config.go) loads them (and optionally a `.env` file via `godotenv`).

Key variables:

- **Server:** `PORT`, `ENV`
- **Database:** `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`, `DB_SSLMODE`
- **JWT:** `JWT_SECRET`, `JWT_EXPIRATION_HOURS`
- **Seeded admin:** `ADMIN_EMAIL`, `ADMIN_PASSWORD`

## API overview

| Scope | Examples |
|-------|-----------|
| Public | `POST /api/v1/auth/login`, `POST /api/v1/auth/signup`, `GET /api/v1/hotels`, hotel/room read endpoints |
| Customer (JWT) | `POST /api/v1/bookings`, `GET /api/v1/bookings` |
| Admin (JWT + admin role) | `/api/v1/admin/hotels`, `/api/v1/admin/.../rooms`, `/api/v1/admin/bookings` |

Full route list and request bodies are in **Swagger** and in [`internal/delivery/http/router.go`](internal/delivery/http/router.go).

## Testing

### Unit tests

- **Application layer:** services tested with mocks in `tests/mocks/` (repositories, token service).
- **HTTP layer:** handler, middleware, router, and validator tests under `internal/delivery/http/`.
- **Domain:** entity tests under `internal/domain/entity/`.
- **Shared:** config, JWT provider, `apperrors`, etc.

Run everything (via Compose tools):

```bash
make test
```

Equivalent locally, if Go is installed:

```bash
go test ./... -count=1
```

### Integration tests

- Lives in `tests/integration/` behind the **`integration` build tag**.
- Uses **Testcontainers** to start a real PostgreSQL instance, migrates, seeds, wires the same stack as production code, and exercises HTTP flows (e.g. booking).

```bash
make test-integration
```

Requirements: Docker available on the host; the Makefile passes through the Docker socket into the tools container.

Skipping long tests:

```bash
go test -short ./...
```

(`TestIntegration_*` skips when `-short` is set.)

## Project layout (high level)

```
cmd/api/                 # Entrypoint, wiring, Swag @title annotations
internal/
  application/           # Services, DTOs, app ports
  config/                 # Env-based configuration
  delivery/http/          # Echo router, handlers, middleware
  domain/entity/          # GORM models + domain logic
  domain/ports/           # Repository interfaces
  infrastructure/         # DB, repositories, JWT, seeder
  shared/apperrors/       # Typed errors for HTTP mapping
docs/
  swagger/                # Generated OpenAPI (swag init)
  ADDING_APIS_AND_FEATURES.md
tests/
  integration/            # Build tag: integration
  mocks/                  # testify/mock for unit tests
```

## Documentation

- **[docs/README.md](docs/README.md)** — index of deeper docs.
- **[Adding APIs and features](docs/ADDING_APIS_AND_FEATURES.md)** — changing APIs, new endpoints, new entities, auth and middleware notes.

## License

MIT (see Swag annotations in `cmd/api/main.go` for the documented API license block).
