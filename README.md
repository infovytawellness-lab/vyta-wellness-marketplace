# Vyta Wellness — Admin Panel

Next.js 16 admin dashboard for the Vyta Wellness Marketplace Go backend
(`../vyta-wellness-marketplace-backend-services`). The layout follows the Cloudflare dashboard:
a sidebar with Quick search (Ctrl K) and Recents, a top bar, and data tables with search, filters,
display options, import, export and an "Add" action.

## Run it

```bash
cp .env.example .env.local     # set VYTA_API_URL
npm install
npm run dev                    # http://localhost:3001
# or: npm run build && npm start
```

`VYTA_API_URL` is where the Go API can be reached **from the machine running this panel**:

| Backend | VYTA_API_URL |
|---|---|
| Production through the SSH tunnel in `endpoints.txt` | `http://127.0.0.1:18080` (default) |
| Local Docker Compose | `http://127.0.0.1:8080` |

For local development, run this from the backend directory, then set `VYTA_API_URL=http://127.0.0.1:8080`
in the admin panel's `.env.local`:

```bash
API_PORT=127.0.0.1:8080 POSTGRES_PORT=127.0.0.1:5433 docker compose up -d --build --wait
```

For production accounts, open the SSH tunnel documented in the backend's `endpoints.txt` and keep it
running while using the panel. Set `VYTA_API_URL=http://127.0.0.1:18080` in `.env.local`.
Local and production accounts are stored separately.

The browser only talks to this app. `app/backend/[...path]/route.ts` forwards `/backend/*` to
`VYTA_API_URL`. It reads the variable on every request, so changing it needs a restart, not a rebuild.
The API's `CORS_ALLOWED_ORIGINS` doesn't need to include the admin's origin.

If sign-in reports that the backend is unreachable, run `curl -i http://localhost:3001/backend/readyz`
from the admin machine. Expect HTTP 200 before trying to sign in. A 502 means the panel cannot reach
its configured backend, so check the Compose stack or the SSH tunnel. If readiness succeeds but
sign-in returns 404, rebuild the local API image so it includes the authentication routes.

Sign in with any account's username or email and password (create one with `POST /api/v1/auth/register`
or from **Accounts › Create account** once you're signed in).

## Pages ↔ backend operations

| Page | Backend endpoints |
|---|---|
| Sign in | `POST /auth/login`, `POST /auth/oauth/{provider}/challenge`, `POST /auth/oauth/{provider}` |
| Overview | `GET /products` (all pages), `GET /healthz`, `GET /readyz`, `GET /auth/me` |
| Products: list, search, filter, sort, columns, paging, CSV/JSON export | `GET /api/v1/products?limit=100&offset=…` |
| Products › Add product | `POST /api/v1/products` (shows 422 field errors and 409 conflicts) |
| Products › Import (CSV/JSON) | one `POST /api/v1/products` per row |
| Product details page / side drawer | `GET /api/v1/products/{id}` |
| My account › Profile | `PUT /auth/me/profile` (Emirates ID left out when blank, so the stored one is kept) |
| My account › Credentials | `POST /auth/me/credentials` (shown only for social-only accounts) |
| My account › Sign-in methods | `POST /auth/me/providers/{provider}/challenge`, `POST /auth/me/providers/{provider}` |
| Accounts › Create account | `POST /auth/register` (the admin stays signed in) |
| System › Health | `GET /healthz`, `GET /readyz` (auto-refresh, latency, history) |
| System › API reference | every route, and where the panel uses it |
| User menu › Sign out | `POST /auth/logout` (revokes the token) |

All 15 backend routes are covered. The session token is kept in `localStorage`. It's cleared on
sign-out, on any 401, and at `expires_at` (24 h).

### Google / Apple

Set `NEXT_PUBLIC_GOOGLE_CLIENT_ID` / `NEXT_PUBLIC_APPLE_CLIENT_ID` to the same values as the backend's
`AUTH_GOOGLE_CLIENT_ID` / `AUTH_APPLE_CLIENT_ID`, then rebuild (`NEXT_PUBLIC_*` values are compiled in).
Until then the buttons show "not configured". The panel gets a nonce from the API, passes it to Google
Identity Services or Sign in with Apple, and posts the returned ID token back.

## Not possible yet (backend limits)

- **There's no admin role.** Any registered account can sign in here. `POST /api/v1/products` needs no token,
  so the panel's sign-in screen is not a security boundary. Add role checks in the API before exposing it.
- No product update, deactivate or delete; no categories or images. The panel shows "View" instead of "Edit".
- No endpoint to list, edit or delete accounts, or to see which providers are linked.
- The product list returns only active products.
- No cart, orders or payments.

## Layout

```
app/
  login/                     sign-in page
  (admin)/                   pages inside the dashboard shell
    page.tsx                 Overview
    products/                list + [id] details
    account/  accounts/new/  system/health/  system/api/
  backend/[...path]/route.ts runtime proxy to the Go API
components/                  Shell (sidebar/topbar), CommandPalette, ui primitives, products/*
lib/                         api client (one function per endpoint), types, session, csv, formatting
```
