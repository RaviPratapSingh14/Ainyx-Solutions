# Ravi Backend

Production-style Go backend using GoFiber, PostgreSQL, SQLC, Uber Zap, and go-playground/validator.

## Stack

- GoFiber for HTTP routing
- PostgreSQL for persistence
- SQLC for typed database access
- pgx/v5 for PostgreSQL connectivity
- Uber Zap for structured logging
- go-playground/validator for request validation

## Project Structure

```text
cmd/server/main.go
config/
db/
  migrations/
  query/
  sqlc/
internal/
  handler/
  repository/
  service/
  routes/
  middleware/
  models/
  logger/
```

Request flow:

```text
Handler -> Service -> Repository -> SQLC -> PostgreSQL
```

## Environment

Copy `.env.example` values into your shell or process manager:

```bash
export APP_ENV=development
export PORT=8080
export DATABASE_URL='postgres://postgres:postgres@localhost:5432/ravi_backend?sslmode=disable'
```

## Run With Docker

```bash
docker compose up --build
```

The API will be available at `http://localhost:8080`.

## Run Locally

Start PostgreSQL and apply the migration in `db/migrations/000001_create_users_table.up.sql`, then run:

```bash
go mod download
go run ./cmd/server
```

## SQLC

Queries live in `db/query/users.sql`, migrations live in `db/migrations`, and generated Go code lives in `db/sqlc`.

Regenerate SQLC code after changing queries or schema:

```bash
sqlc generate
```

## API Examples

Create user:

```bash
curl -X POST http://localhost:8080/users \
  -H 'Content-Type: application/json' \
  -d '{"name":"Alice","dob":"1990-05-10"}'
```

Get user:

```bash
curl http://localhost:8080/users/1
```

List users with pagination:

```bash
curl 'http://localhost:8080/users?page=1&limit=10'
```

Update user:

```bash
curl -X PUT http://localhost:8080/users/1 \
  -H 'Content-Type: application/json' \
  -d '{"name":"Alice Smith","dob":"1990-05-10"}'
```

Delete user:

```bash
curl -X DELETE http://localhost:8080/users/1
```

## Responses

Create and update:

```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10"
}
```

Get user:

```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10",
  "age": 35
}
```

List users:

```json
[
  {
    "id": 1,
    "name": "Alice",
    "dob": "1990-05-10",
    "age": 35
  }
]
```

Validation errors return `400`, missing users return `404`, unexpected failures return `500`, and successful deletes return `204 No Content`.

## Tests

```bash
go test ./...
```
