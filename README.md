# vyta-wellness-marketplace
Official repository for the Vyta Wellness Marketplace. This platform powers the end-to-end online shopping experience for health and wellness products, featuring seamless catalog browsing, user account management, shopping cart functionality, and secure order processing.

## Backend Services

This branch contains the Go backend API: catalog, accounts, cart and orders for health and wellness products.

**Stack:** Go 1.26 · standard-library `net/http` router · PostgreSQL 16 (`pgx`) · embedded SQL migrations (`goose`) · structured logging (`log/slog`) · Docker Compose

## Quick start

### Option A — everything in Docker (no Go install needed)

```bash
cp .env.example .env      # optional; defaults work without it
docker compose up -d --build
curl localhost:8080/healthz
```

### Option B — API on your machine, Postgres in Docker

Requires Go 1.26+ ([install](https://go.dev/doc/install)).

```bash
cp .env.example .env
make db-up      # Postgres on localhost:5433
make run        # API on localhost:8080
```

Run `make help` to list all commands (`test`, `vet`, `fmt`, `build`, `up`, `down`, `logs`).

## API

All responses are JSON. Errors use one shape:

```json
{ "error": { "code": "validation_failed", "message": "...", "fields": { "sku": "is required" } } }
```

| Method | Path                     | Description                                   |
|--------|--------------------------|-----------------------------------------------|
| GET    | `/healthz`               | Liveness check (process is up)                |
| GET    | `/readyz`                | Readiness check (database reachable)          |
| GET    | `/api/v1/products`       | List active products (`?limit=20&offset=0`, max limit 100) |
| GET    | `/api/v1/products/{id}`  | Get one product by UUID                       |
| POST   | `/api/v1/products`       | Create a product                              |

Create a product:

```bash
curl -X POST localhost:8080/api/v1/products \
  -H 'Content-Type: application/json' \
  -d '{"sku":"VIT-C-500","name":"Vitamin C 500mg","description":"Immune support","price_cents":1299,"currency":"USD","stock":50}'
```

Prices are stored as integer minor units (`price_cents`) to avoid floating-point rounding errors.

## Project layout

```
cmd/api/                     # entrypoint: config, DB, migrations, HTTP server, graceful shutdown
internal/
  config/                    # environment-based configuration
  server/                    # route registration + middleware chain
  httpx/                     # JSON helpers, request decoding, middleware (request ID, logging, recover, CORS)
  health/                    # /healthz and /readyz
  catalog/                   # products domain: model, validation, service, repository, HTTP handler
  platform/
    database/                # pgx pool + embedded migrations (migrations/*.sql)
    logger/                  # slog setup (text in dev, JSON in production)
```

Each business domain (`catalog`, and later `users`, `cart`, `orders`) is a self-contained package
with the same structure: **handler → service → repository**. To add one, copy `internal/catalog`'s structure
and register its handler in `internal/server/server.go`.

## Database migrations

Migrations live in `internal/platform/database/migrations/` and are embedded into the binary.
With `AUTO_MIGRATE=true` (the default), they run on startup. Add a new file with the next number,
e.g. `00002_create_users.sql`, using `-- +goose Up` / `-- +goose Down` sections.

## Configuration

| Variable               | Default                 | Description                              |
|------------------------|-------------------------|------------------------------------------|
| `DATABASE_URL`         | — (required)            | PostgreSQL connection string             |
| `APP_ENV`              | `development`           | `production` switches logs to JSON       |
| `HTTP_ADDR`            | `:8080`                 | Listen address                           |
| `LOG_LEVEL`            | `info`                  | `debug`, `info`, `warn`, `error`         |
| `AUTO_MIGRATE`         | `true`                  | Apply migrations on startup              |
| `CORS_ALLOWED_ORIGINS` | `http://localhost:3000` | Comma-separated origins (`*` for any)    |
| `SHUTDOWN_TIMEOUT`     | `15s`                   | Graceful shutdown deadline               |

## Roadmap

- [x] Service skeleton, health checks, Postgres, migrations, Docker
- [x] Catalog: list / get / create products
- [ ] Catalog: update / delete, categories, images, search
- [ ] Users & authentication (JWT)
- [ ] Cart
- [ ] Orders & checkout / payments
- [ ] CI pipeline (lint, test, build image)
