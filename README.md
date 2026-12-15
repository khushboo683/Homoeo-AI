# Homoeo AI

E-commerce site for a homeopathic store. Customers upload a prescription or describe symptoms; the app builds a cart, with doctor approval for AI-suggested medicines.

- `backend/` Go API (stdlib `net/http`, PostgreSQL). Route stubs for auth, catalog, cart, orders, prescriptions, ai, doctor.
- `web/` Next.js (App Router) + TypeScript + Tailwind. Route groups: storefront, `/doctor`, `/admin`.
- `backend/migrations/` SQL schema.

## Run locally

```bash
make db        # Postgres (schema loaded from migrations on first start)
make backend   # API on :8080, GET /healthz
make web       # Web on :3000
```

Copy `web/.env.example` to `web/.env.local` if the API is not on `localhost:8080`.

## Using Postgres for the catalog

The default build serves sample data from memory. To use the real database:

```bash
make db
cd backend
for f in migrations/*.sql seeds/seed_sample.sql; do psql "$DATABASE_URL" -f $f; done   # if not using docker-compose init
go get github.com/jackc/pgx/v5 && go mod tidy
go run -tags postgres ./cmd/api
```

The Postgres store (`internal/catalog/pgstore`) is behind the `postgres` build tag and has not been compiled or tested yet.

## Auth

Register, login, logout and `GET /api/auth/me` use server-side sessions: a random token in an HttpOnly, SameSite=Lax cookie, with only its SHA-256 hash stored in the `sessions` table (migration `0003_sessions.sql`). Passwords use PBKDF2-SHA256 (600k iterations, standard library). Registration always creates a `customer`; promote doctors, pharmacists and admins directly in the database:

```sql
UPDATE users SET role = 'admin' WHERE email = 'you@example.com';
```

Protect a route with `authSvc.Require()` (any signed-in user) or `authSvc.Require(auth.RoleAdmin)`. Set `COOKIE_SECURE=true` when serving over HTTPS. Without `-tags postgres`, accounts live in memory and vanish on restart.

Not built yet: login rate limiting, password reset, email verification.

## Status

Done: catalog (list, search, detail) and auth. Cart, orders, Rx upload and the AI/doctor flow are still `501` stubs.

## Design notes

- Rx parsing and AI suggestions are drafts the user confirms; a pharmacist verifies Rx orders before dispatch.
- AI suggestions are labelled "pending doctor review" until approved.
- Check local regulations on prescription-based sales before launch.
