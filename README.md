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

## Status

Scaffold only: all `/api/*` routes return 501. Next: auth, catalog, cart/orders, then Rx upload and the AI/doctor flow.

## Design notes

- Rx parsing and AI suggestions are drafts the user confirms; a pharmacist verifies Rx orders before dispatch.
- AI suggestions are labelled "pending doctor review" until approved.
- Check local regulations on prescription-based sales before launch.
