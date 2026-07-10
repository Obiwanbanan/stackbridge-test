# Subscriptions Aggregation Service

## Run with Docker Compose

```bash
cp .env.example .env
docker compose up --build
```

- App url: `http://localhost:8080`
- Swagger UI: `http://localhost:8080/swagger/index.html`

Migrations are applied automatically on startup.

Local run without Docker:

```bash
DB_CONN="postgres://subscriptions:subscriptions@localhost:5432/subscriptions?sslmode=disable" \
  go run ./cmd/subscriptions -config config.yaml
```

## Tests

```bash
go test ./...
```

## Regenerate Swagger docs

```bash
swag init -g cmd/subscriptions/main.go --output docs --parseInternal
```
