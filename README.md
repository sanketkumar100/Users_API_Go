# user-api

Simple Go REST API that manages users with name and date-of-birth.

## Run locally

1. Create a `.env` with DB credentials (see `.env.example`)
2. Run migrations:

```bash
go run ./cmd/migrate
```

3. Start server:

```bash
go run ./cmd/server
```

## Endpoints

- `GET /health`
- `POST /users`
- `GET /users`
- `GET /users/:id`
- `PUT /users/:id`
- `DELETE /users/:id`

## Tech

- Fiber
- SQLC
- Zap
- go-playground/validator
