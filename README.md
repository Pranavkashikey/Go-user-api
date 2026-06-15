# go-user-api

A RESTful API built with **Go + Fiber + PostgreSQL + SQLC** that manages users with a dynamically calculated age field.

---

## Tech Stack

| Layer | Library |
|---|---|
| HTTP framework | [GoFiber v2](https://gofiber.io/) |
| Database | PostgreSQL |
| DB access layer | [SQLC](https://sqlc.dev/) (generated, checked in) |
| Input validation | [go-playground/validator v10](https://github.com/go-playground/validator) |
| Logging | [Uber Zap](https://github.com/uber-go/zap) |
| Config | `godotenv` + OS env vars |

---

## Project Structure

```
.
├── cmd/server/main.go          # Entrypoint – wires everything together
├── config/config.go            # Config loader (env vars / .env)
├── db/
│   ├── migrations/             # Raw SQL migrations (up/down)
│   ├── queries/                # SQLC query definitions
│   └── sqlc/                   # SQLC-generated Go code (committed)
├── internal/
│   ├── handler/                # HTTP handlers (Fiber)
│   ├── repository/             # Data-access layer (wraps SQLC)
│   ├── service/                # Business logic + age calculation
│   ├── routes/                 # Route registration
│   ├── middleware/             # RequestID + request-logger middleware
│   ├── models/                 # Request / response structs
│   └── logger/                 # Uber Zap wrapper
├── Dockerfile
├── docker-compose.yml
├── sqlc.yaml
└── .env.example
```

---

## Prerequisites

- Go 1.22+
- PostgreSQL 14+ **or** Docker + Docker Compose

---

## Quick Start (Docker – recommended)

```bash
git clone https://github.com/<your-username>/go-user-api.git
cd go-user-api

# Start Postgres + API in one command
docker compose up --build
```

The API is now available at `http://localhost:8080`.

---

## Quick Start (local)

### 1. Clone & install dependencies

```bash
git clone https://github.com/<your-username>/go-user-api.git
cd go-user-api
go mod tidy
```

### 2. Configure environment

```bash
cp .env.example .env
# Edit .env and set your Postgres credentials
```

### 3. Create the database & run migrations

```bash
psql -U postgres -c "CREATE DATABASE userdb;"
psql -U postgres -d userdb -f db/migrations/001_create_users.up.sql
```

### 4. Run the server

```bash
go run ./cmd/server
```

Server starts on `http://localhost:8080` (or the port set in `.env`).

---

## API Reference

### Health check

```
GET /health
```

---

### Create a user

```
POST /users
Content-Type: application/json

{
  "name": "Alice",
  "dob": "1990-05-10"
}
```

**Response – 201 Created**
```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10"
}
```

---

### Get a user by ID (includes age)

```
GET /users/1
```

**Response – 200 OK**
```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10",
  "age": 35
}
```

---

### List all users (paginated, includes age)

```
GET /users?page=1&limit=10
```

**Response – 200 OK**
```json
{
  "data": [
    { "id": 1, "name": "Alice", "dob": "1990-05-10", "age": 35 }
  ],
  "total": 1,
  "page": 1,
  "limit": 10,
  "total_pages": 1
}
```

---

### Update a user

```
PUT /users/1
Content-Type: application/json

{
  "name": "Alice Updated",
  "dob": "1991-03-15"
}
```

**Response – 200 OK**
```json
{
  "id": 1,
  "name": "Alice Updated",
  "dob": "1991-03-15"
}
```

---

### Delete a user

```
DELETE /users/1
```

**Response – 204 No Content**

---

## Response Headers

Every response includes `X-Request-Id` — a unique UUID per request for tracing.

---

## Running Tests

```bash
go test ./...
```

The age-calculation logic (`CalculateAge`) is unit-tested in `internal/service/user_service_test.go`.

---

## Regenerating SQLC code

If you modify `db/queries/users.sql` or `db/migrations/`:

```bash
# Install sqlc
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest

# Regenerate
sqlc generate
```

---

## Environment Variables

| Variable | Default | Description |
|---|---|---|
| `SERVER_PORT` | `8080` | Port the HTTP server listens on |
| `APP_ENV` | `development` | `development` or `production` (affects log format) |
| `DB_HOST` | `localhost` | Postgres host |
| `DB_PORT` | `5432` | Postgres port |
| `DB_USER` | `postgres` | Postgres user |
| `DB_PASSWORD` | `postgres` | Postgres password |
| `DB_NAME` | `userdb` | Postgres database name |
| `DB_SSLMODE` | `disable` | Postgres SSL mode |
