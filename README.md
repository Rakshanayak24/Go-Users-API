# go-users-api

A RESTful API built with **Go + GoFiber** that manages users with their name and date of birth, dynamically calculating each user's age on every fetch.

---

## Tech Stack

| Concern | Library |
|---|---|
| HTTP framework | [GoFiber v2](https://gofiber.io/) |
| Database | PostgreSQL |
| DB access layer | [SQLC](https://sqlc.dev/) (generated) |
| Logging | [Uber Zap](https://github.com/uber-go/zap) |
| Validation | [go-playground/validator v10](https://github.com/go-playground/validator) |
| Container | Docker + Docker Compose |

---

## Project Structure

```
go-users-api/
├── cmd/
│   └── server/
│       └── main.go            # Entry point
├── config/
│   └── config.go              # Env-based configuration
├── db/
│   ├── migrations/
│   │   └── 001_create_users.sql
│   └── sqlc/
│       ├── db.go              # SQLC generated queries
│       ├── models.go          # SQLC generated models
│       └── querier.go         # SQLC generated interface
├── internal/
│   ├── handler/
│   │   └── user_handler.go    # HTTP handlers
│   ├── middleware/
│   │   └── middleware.go      # RequestID, Logger, Recover
│   ├── models/
│   │   └── user.go            # Request/Response structs
│   ├── repository/
│   │   └── user_repository.go # Data-access layer
│   ├── routes/
│   │   └── routes.go          # Route registration
│   ├── service/
│   │   ├── user_service.go    # Business logic + age calc
│   │   └── user_service_test.go
│   └── logger/
│       └── logger.go          # Zap logger singleton
├── sqlc.yaml
├── Dockerfile
├── docker-compose.yml
├── Makefile
└── .env.example
```

---

## Prerequisites

- Go 1.22+
- PostgreSQL 14+ (or Docker)
- [SQLC](https://docs.sqlc.dev/en/latest/overview/install.html) *(only needed if you modify queries)*

---

## Quick Start

### Option A — Docker Compose (recommended)

```bash
# 1. Clone the repository
git clone https://github.com/your-username/go-users-api.git
cd go-users-api

# 2. Start PostgreSQL + API
# Run PowerShell as Administrator
ping google.com
choco install make
docker run --rm -v "${PWD}:/app" -w /app golang:1.22-alpine go mod tidy
make docker-up

# 3. API is available at http://localhost:3000
```

### Option B — Run locally

```bash
# 1. Clone
git clone https://github.com/your-username/go-users-api.git
cd go-users-api

# 2. Copy and edit environment variables
cp .env.example .env
# edit .env with your PostgreSQL credentials

# 3. Create the database and run the migration
psql -U postgres -c "CREATE DATABASE usersdb;"
psql -U postgres -d usersdb -f db/migrations/001_create_users.sql

# 4. Install dependencies and run
go mod tidy
make run
# or: go run ./cmd/server
```

---

## Environment Variables

| Variable | Default | Description |
|---|---|---|
| `APP_ENV` | `development` | `development` or `production` |
| `PORT` | `3000` | HTTP listen port |
| `DB_HOST` | `localhost` | PostgreSQL host |
| `DB_PORT` | `5432` | PostgreSQL port |
| `DB_USER` | `postgres` | PostgreSQL username |
| `DB_PASSWORD` | `postgres` | PostgreSQL password |
| `DB_NAME` | `usersdb` | PostgreSQL database name |
| `DB_SSLMODE` | `disable` | PostgreSQL SSL mode |

---

## API Reference

Base URL: `http://localhost:3000/api/v1`

### Health Check

```
GET /health
```

---

### Create User

```
POST /api/v1/users
Content-Type: application/json

{
  "name": "Alice",
  "dob": "1990-05-10"
}
```

**Response `201 Created`:**
```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10"
}
```

---

### Get User by ID

```
GET /api/v1/users/:id
```

**Response `200 OK`:**
```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10",
  "age": 35
}
```

---

### Update User

```
PUT /api/v1/users/:id
Content-Type: application/json

{
  "name": "Alice Updated",
  "dob": "1991-03-15"
}
```

**Response `200 OK`:**
```json
{
  "id": 1,
  "name": "Alice Updated",
  "dob": "1991-03-15"
}
```

---

### Delete User

```
DELETE /api/v1/users/:id
```

**Response `204 No Content`**

---

### List Users (paginated)

```
GET /api/v1/users?page=1&limit=10
```

**Response `200 OK`:**
```json
{
  "data": [
    {
      "id": 1,
      "name": "Alice",
      "dob": "1990-05-10",
      "age": 35
    }
  ],
  "total": 1,
  "page": 1,
  "limit": 10
}
```

---

## Running Tests

```bash
make test
# or
go test ./... -v -race
```

The `service` package contains unit tests for the `CalculateAge` function covering:
- Birthday already passed this year
- Birthday not yet reached this year
- Birthday is today
- Newborn (same day)
- Classic fixed date (`1990-05-10`)

---

## Middleware

| Middleware | Behaviour |
|---|---|
| **RequestID** | Injects `X-Request-Id` UUID header into every response |
| **Logger** | Logs method, path, status code, duration, IP, and request ID via Zap |
| **Recover** | Catches panics and returns `500 Internal Server Error` |

---

## Regenerating SQLC Code

If you modify `db/sqlc/query.sql` or the migration schema:

```bash
make sqlc
# or
sqlc generate
```

---

## Makefile Targets

| Target | Description |
|---|---|
| `make run` | Run the API locally |
| `make build` | Compile to `./server` binary |
| `make test` | Run all tests with race detector |
| `make tidy` | Tidy Go modules |
| `make sqlc` | Regenerate SQLC code |
| `make docker-up` | Build and start Docker Compose stack |
| `make docker-down` | Stop and remove containers + volumes |
| `make docker-logs` | Tail API container logs |
