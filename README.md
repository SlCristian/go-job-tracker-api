# Go Job Tracker API

[![CI](https://github.com/SlCristian/go-job-tracker-api/actions/workflows/ci.yml/badge.svg)](https://github.com/SlCristian/go-job-tracker-api/actions/workflows/ci.yml)

A small REST API to track job applications — built with **Go**, the standard library `net/http` router, `database/sql` and **PostgreSQL**. It supports an in-memory store for quick demos/tests and a PostgreSQL store for persistence.

I built this project to ramp up on Go backend development while modeling a real workflow: tracking applications through the stages `saved → applied → interview → offer / rejected`.

## Features

- CRUD endpoints for job applications: `GET`, `POST`, `PUT`, `DELETE`
- Filter by status (`?status=applied`) and aggregated counts (`GET /stats`)
- Input validation with clear field-level error responses
- Two interchangeable stores behind a `Store` interface:
  - `MemoryStore` — zero-setup local demo and unit tests
  - `PostgresStore` — `database/sql` + `pgx/v5/stdlib`, with connection pool settings
- Go 1.22+ `http.ServeMux` method/path patterns — no third-party router
- Structured request logging and panic recovery middleware
- Graceful shutdown with timeouts
- Unit tests with `httptest` (no database required)
- CI pipelines for **GitHub Actions** and **GitLab CI** (`go vet`, `go test -race`, `go build`)
- PostgreSQL schema as a migration and `docker-compose.yml` for local setup

## Tech stack

| Layer | Choice |
|---|---|
| Language | Go (1.25+) |
| HTTP | `net/http` (stdlib), `ServeMux` patterns |
| Database | PostgreSQL, `database/sql`, `github.com/jackc/pgx/v5/stdlib` |
| Tests | `testing`, `net/http/httptest` |
| Local infra | Docker Compose (PostgreSQL 16) |
| CI | GitHub Actions, GitLab CI |

## Project layout

```text
.
├── cmd/api/main.go                 # entrypoint, config, graceful shutdown
├── internal/application/
│   ├── model.go                    # Application, input, validation
│   ├── store.go                    # Store interface + MemoryStore
│   ├── postgres.go                 # PostgresStore
│   ├── handler.go                  # HTTP handlers, router, middleware
│   └── handler_test.go             # handler + validation + routing tests
├── migrations/001_create_applications.sql
├── docker-compose.yml
├── .env.example
├── .github/workflows/ci.yml
├── .gitlab-ci.yml
└── go.mod
```

## Requirements

- Go 1.25+ (only needed to run or test the API locally)
- Docker (optional, only if you want PostgreSQL instead of the in-memory store)

## Quick start

### Option A — In-memory store (no database needed)

```bash
go run ./cmd/api
# server listening addr=:8080 (in-memory store)
```

### Option B — PostgreSQL with Docker Compose

```bash
docker compose up -d          # starts PostgreSQL and applies migrations/001_create_applications.sql
export DATABASE_URL="postgres://jobtracker:jobtracker@localhost:5432/jobtracker?sslmode=disable"
go run ./cmd/api
```

On Windows PowerShell:

```powershell
docker compose up -d
$env:DATABASE_URL = "postgres://jobtracker:jobtracker@localhost:5432/jobtracker?sslmode=disable"
go run ./cmd/api
```

Environment variables:

| Variable | Default | Description |
|---|---|---|
| `PORT` | `8080` | HTTP port |
| `DATABASE_URL` | *(empty)* | PostgreSQL DSN. When empty, the in-memory store is used. |

## API

Base path: `http://localhost:8080`

| Method | Path | Description |
|---|---|---|
| `GET` | `/health` | Liveness check |
| `GET` | `/applications` | List applications (optional `?status=saved\|applied\|interview\|offer\|rejected`) |
| `POST` | `/applications` | Create an application |
| `GET` | `/applications/{id}` | Get one application |
| `PUT` | `/applications/{id}` | Replace an application |
| `DELETE` | `/applications/{id}` | Delete an application |
| `GET` | `/stats` | Total and counts by status |

### Request body (`POST` / `PUT`)

```json
{
  "company": "Sezzle",
  "role": "Software Engineer Intern",
  "status": "applied",
  "url": "https://www.linkedin.com/jobs/view/4493666006/",
  "notes": "Remote, Peru"
}
```

- `company` and `role` are required (max 120 characters each).
- `status` is optional and defaults to `saved`; allowed values: `saved`, `applied`, `interview`, `offer`, `rejected`.
- `url` is optional and must be an `http(s)` URL.
- `notes` is optional (max 2000 characters).
- Unknown fields, trailing JSON and malformed bodies are rejected with `400`.

### Examples

```bash
# Health
curl http://localhost:8080/health

# Create
curl -X POST http://localhost:8080/applications \
  -H "Content-Type: application/json" \
  -d '{"company":"Sezzle","role":"Software Engineer Intern","status":"applied"}'

# List (optionally filtered by status)
curl "http://localhost:8080/applications?status=applied"

# Get one
curl http://localhost:8080/applications/1

# Update
curl -X PUT http://localhost:8080/applications/1 \
  -H "Content-Type: application/json" \
  -d '{"company":"Sezzle","role":"Software Engineer Intern","status":"interview","notes":"Technical interview scheduled"}'

# Stats
curl http://localhost:8080/stats

# Delete
curl -X DELETE http://localhost:8080/applications/1
```

Example `GET /stats` response:

```json
{
  "total": 3,
  "by_status": {
    "saved": 1,
    "applied": 2,
    "interview": 0,
    "offer": 0,
    "rejected": 0
  }
}
```

Example validation error (`400`):

```json
{
  "error": "validation failed",
  "fields": {
    "company": "is required",
    "url": "must be a valid http(s) URL"
  }
}
```

## Tests

```bash
go test ./...
go test -race -coverprofile=coverage.out ./...
go vet ./...
go build ./...
```

The tests use an in-memory store behind `httptest`, so they run without PostgreSQL or Docker.

## Design decisions

- **Standard library first.** Go 1.22's `ServeMux` supports `GET /applications/{id}` patterns, so a third-party router is unnecessary for this size.
- **Store interface.** Handlers depend on `Store`, making it trivial to test with `MemoryStore` and to add other databases later.
- **Both stores, one API.** Running without `DATABASE_URL` makes the project easy to try; setting it switches to PostgreSQL without code changes.
- **`database/sql` with `pgx/v5/stdlib`.** Keeps the repository layer portable while using a modern PostgreSQL driver.
- **Validation at the boundary.** Input is normalized and validated before reaching the store; errors are returned per field.
- **Operational basics included.** Server timeouts, graceful shutdown, structured logs and panic recovery are part of `main.go`/middleware.

## Possible next steps

- Authentication (API key or JWT) and per-user applications
- Pagination and sorting on `GET /applications`
- Integration tests against PostgreSQL using testcontainers or a CI service
- OpenAPI specification and a small React/TypeScript frontend

## Author

**Ronaldo Cristian Salazar López**
- LinkedIn: [linkedin.com/in/ronaldosalazar](https://www.linkedin.com/in/ronaldosalazar)
- GitHub: [github.com/SlCristian](https://github.com/SlCristian)

MIT License — see [LICENSE](LICENSE).
