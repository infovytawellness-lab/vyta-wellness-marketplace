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

| Method | Path                               | Description                                        |
|--------|------------------------------------|----------------------------------------------------|
| GET    | `/healthz`                         | Liveness check (process is up)                     |
| GET    | `/readyz`                          | Readiness check (database reachable)               |
| GET    | `/api/v1/config`                   | Store currency and languages                       |
| GET    | `/api/v1/categories/tree`          | Category menu                                      |
| GET    | `/api/v1/categories/{path}`        | Category page; add `/products` for its products    |
| GET    | `/api/v1/products`                 | Product cards with filters, search and sorting     |
| GET    | `/api/v1/products/facets`          | Filter options with counts                         |
| GET    | `/api/v1/products/{slug-or-id}`    | Product page with sizes, flavors and variants      |
| GET    | `/api/v1/search/suggest?q=`        | Autocomplete                                       |
| GET    | `/api/v1/products/{slug}/nutrition`| Nutrition table for a flavor                       |
| GET    | `/api/v1/products/{slug}/related`  | Similar / bought-together / upsell products        |
| GET    | `/api/v1/products/{slug}/reviews`  | Approved reviews; `/summary` for the star breakdown|
| *      | `/api/v1/reviews/...`, `/api/v1/me/reviews` | Write, edit, delete reviews; helpful votes |
| *      | `/api/v1/me/favorites`             | Favorite products (heart)                          |
| *      | `/api/v1/admin/...`                | Catalog management (admin or manager token)        |

The full list, with request bodies, is in [`endpoints.txt`](endpoints.txt) and the Postman
collection. Admin routes need an account whose `role` is `admin` or `manager`; make the first admin
with SQL: `UPDATE accounts SET role = 'admin' WHERE email = '...';`

A product has one or more **variants** (for example 907 g / Banoffee Pie), each with its own SKU,
price, old price (`compare_at_price_cents`), stock and reward points. New products start as drafts;
publishing needs a priced active variant and a category. Product images live in Cloudflare R2: the
admin app asks for a pre-signed upload URL, uploads the file directly, then attaches its key.

Every stock change goes through one function (`inventory.Apply`) that updates the stock and writes a
row to `stock_movements` in the same transaction; removals take stock from the batch with the
earliest best-before date first. Reviews are moderated: only approved reviews are public, and the
rating summary (`product_rating_summary`) is recalculated whenever a review is approved, rejected,
edited or deleted.

All prices are in **AED** (UAE dirham) only; the currency is fixed in code and the database rejects
any other. Prices are stored as integer fils (`price_cents`, 1 AED = 100) to avoid floating-point
rounding errors.

### Account and sign-in API

All paths below start with `/api/v1/auth`. Protected endpoints require
`Authorization: Bearer <access_token>`.

| Method | Path | Request / result | Protected |
|--------|------|------------------|-----------|
| POST | `/register` | Profile fields, `email`, `username`, `password` → `201` session | No |
| POST | `/login` | `login` (username or email), `password` → `200` session | No |
| POST | `/logout` | Revoke this session → `204` | Yes |
| GET | `/me` | Current account → `200` | Yes |
| PUT | `/me/profile` | Complete or update profile fields → `200` account | Yes |
| POST | `/me/credentials` | `username`, `password` → `200` account (one-time setup for social accounts) | Yes |
| POST | `/oauth/{provider}/challenge` | Empty body → `200` with `{ "nonce": "..." }` | No |
| POST | `/oauth/{provider}` | `{ "id_token": "..." }` → `200` session | No |
| POST | `/me/providers/{provider}/challenge` | Empty body → `200` with `{ "nonce": "..." }` | Yes |
| POST | `/me/providers/{provider}` | `{ "id_token": "..." }` → `204` | Yes |

#### Register with a password

```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"first_name":"Ali","last_name":"Ahmed","email":"ali@example.com","address":"Dubai, UAE","emirates_id":"784-2000-0000000-1","phone_number":"+971501234567","username":"ali_ahmed","password":"an example passphrase"}'
```

To sign in again, send `{"login":"ali_ahmed","password":"an example passphrase"}` to `/login`.
Emails and usernames are case-insensitive. Usernames are 3–32 ASCII letters, digits or
underscores. Passwords need at least 15 characters and may be at most 256 UTF-8 bytes.
Phone numbers use international format, and Emirates IDs accept 15 digits beginning with `784`, with or without the standard hyphens. These are format checks, not verification of email ownership for password sign-up, phone ownership, or Emirates ID validity.

Registration and all login methods return `access_token`, `token_type` (`Bearer`), `expires_at` and
`user`. Sessions expire after 24 hours; logout revokes the current token. The `user` object includes
`profile_complete` and `emirates_id_on_file`; the Emirates ID itself is never returned.

#### Continue with Google or Apple

1. Use `google` or `apple` as `{provider}`. Obtain a nonce from `/oauth/{provider}/challenge`.
2. Pass the nonce unchanged to Google Identity Services or Sign in with Apple and check the provider response belongs to the login your client initiated (including `state` where applicable). The provider ID token must contain that nonce. The nonce expires after 5 minutes and can be used once.
3. Post the provider **ID token** to `/oauth/{provider}`. The API validates the signed token and uses the provider's stable subject to find the account. A verified email is required only when creating a new account. Apple private relay addresses are accepted.
4. If `user.profile_complete` is `false`, show the onboarding form and send `first_name`, `last_name`, `address`, `phone_number` and `emirates_id` to `PUT /me/profile`. After an Emirates ID is on file, omit it on subsequent updates to keep the stored value. For future checkout integration, enforce profile completion on the server as well.

#### Use several sign-in methods on one account

Sign in with an existing method, get a nonce from `/me/providers/{provider}/challenge`, then submit
the provider ID token to `/me/providers/{provider}` using the same bearer session. The next time,
the user can sign in via the usual `/oauth/{provider}` flow. Google and Apple can each be linked once.
Accounts are never joined by email alone. If social sign-up returns `409 account_conflict`, sign in to
the existing account and use the linking flow. A social user can also set their own username and
password via `/me/credentials`.

#### Local setup and deployment

Set `AUTH_EMIRATES_ID_KEY` in `.env` to the output of `openssl rand -base64 32` before trying registration
or profile completion. Keep the key in your secret store and back it up separately from the database;
changing the key without re-encrypting existing records makes their IDs unreadable. For social login, set
`AUTH_GOOGLE_CLIENT_ID` to the Google OAuth client ID and `AUTH_APPLE_CLIENT_ID` to the Apple Services ID
(web) or App ID (native) whose ID tokens your frontend submits. Configure the frontend's origins and
return URLs with the providers. An unconfigured provider returns `503`.

Serve auth over HTTPS, keep bearer tokens out of logs and URLs, and rate-limit public auth routes at
your reverse proxy. Schedule database cleanup of rows in `account_sessions` and `account_oauth_challenges`
where `expires_at <= now()`; the API rejects expired rows even before cleanup runs.

Run the database-backed tests (auth, catalog, categories, migrations, full API routes) against a
PostgreSQL test database whose user can create schemas:

```bash
TEST_DATABASE_URL='postgres://USER:PASSWORD@localhost:5433/vyta_test?sslmode=disable' go test ./...
```

Without `TEST_DATABASE_URL` (or the older `AUTH_TEST_DATABASE_URL`) those tests are skipped.
To also check the real R2 bucket: `STORAGE_LIVE_TEST=1` with the `STORAGE_*` variables loaded.

These tests apply the real migrations in an isolated schema and use locally signed Google/Apple test
tokens. A live provider smoke test requires your registered clients and frontend.

## Project layout

```
cmd/api/                     # entrypoint: config, DB, migrations, HTTP server, graceful shutdown
internal/
  config/                    # environment-based configuration
  server/                    # route registration + middleware chain
  httpx/                     # JSON helpers, request decoding, middleware (request ID, logging, recover, CORS)
  health/                    # /healthz and /readyz
  catalog/                   # products, variants, brands, tags, options, product images
  category/                  # category tree (menu) and admin management
  media/                     # pre-signed image upload URLs
  inventory/                 # stock ledger, batches (best-before, FEFO), admin stock routes
  review/                    # reviews, moderation, rating summary, helpful votes
  wishlist/                  # customer favorites
  site/                      # public store configuration
  auth/                      # accounts, roles, password and provider sign-in, profile and sessions
  platform/
    database/                # pgx pool + embedded migrations (migrations/*.sql); dbtest/ for tests
    storage/                 # Cloudflare R2 (S3-compatible) client
    logger/                  # slog setup (text in dev, JSON in production)
```

Each business domain (`catalog`, `auth`, and later `cart`, `orders`) is a self-contained package
with the same structure: **handler → service → repository**. To add one, copy `internal/catalog`'s structure
and register its handler in `internal/server/server.go`.

## Database migrations

Migrations live in `internal/platform/database/migrations/` and are embedded into the binary.
With `AUTO_MIGRATE=true` (the default), they run on startup. Add a new file with the next number,
e.g. `00015_carts.sql`, using `-- +goose Up` / `-- +goose Down` sections.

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
| `AUTH_EMIRATES_ID_KEY`  | —                       | Base64-encoded 32-byte key; required to save an Emirates ID |
| `AUTH_GOOGLE_CLIENT_ID` | —                      | Expected Google ID-token audience |
| `AUTH_APPLE_CLIENT_ID` | —                       | Expected Apple ID-token audience |
| `STORAGE_ENDPOINT`     | —                       | R2 S3 endpoint, `https://<account-id>.r2.cloudflarestorage.com` |
| `STORAGE_REGION`       | `auto`                  | Region for request signing |
| `STORAGE_BUCKET`       | —                       | Bucket holding product images |
| `STORAGE_ACCESS_KEY_ID` / `STORAGE_SECRET_ACCESS_KEY` | — | R2 API token keys (read & write for uploads) |
| `STORAGE_PUBLIC_BASE_URL` | —                    | Public URL of the bucket; needed to attach images |

## Roadmap

- [x] Service skeleton, health checks, Postgres, migrations, Docker
- [x] Catalog: products with variants, brands, tags, options, categories, images, filters, search
- [x] Admin roles and protected admin routes
- [x] Product page: highlights, details content, nutrition, stock batches, related products, reviews, favorites
- [x] Accounts: password, Google and Apple authentication, profile completion and provider linking
- [ ] Cart
- [ ] Orders & checkout / payments
- [ ] CI pipeline (lint, test, build image)
