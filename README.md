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

## Status

Scaffold only: all `/api/*` routes return 501. Next: auth, catalog, cart/orders, then Rx upload and the AI/doctor flow.

## Design notes

- Rx parsing and AI suggestions are drafts the user confirms; a pharmacist verifies Rx orders before dispatch.
- AI suggestions are labelled "pending doctor review" until approved.
- Check local regulations on prescription-based sales before launch.
