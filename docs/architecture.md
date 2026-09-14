# Architecture

System-level view of the five Docker Compose services, their traffic paths,
and the external APIs the backend depends on. For "how is the code inside
`backend/`/`frontend/` organized," see `CLAUDE.md` instead — this doc is the
one level up: what talks to what over the network.

## Services and traffic

```mermaid
graph TB
    Browser(["Browser"])

    subgraph compose["docker compose network"]
        Nginx["nginx : 80\n(single entry point)"]
        Web["web — Next.js\n:3000"]
        Api["api — Go / chi\n:8080"]
        Admin["admin — GoAdmin\n:9033"]
        DB[("Postgres\n:5432")]
    end

    Viator["Viator Partner API\n(tour catalog + excursions)"]
    Geoapify["Geoapify Places API\n(hotels)"]
    Wikipedia["Wikipedia REST API\n(city summaries)"]
    Frankfurter["frankfurter.app\n(ECB exchange rates)"]

    Browser -->|":80"| Nginx
    Nginx -->|"location /"| Web
    Nginx -->|"location /api/"| Api
    Nginx -->|"location /admin/, /uploads/"| Admin

    Browser -.->|"client-side fetch\nNEXT_PUBLIC_API_URL"| Api
    Browser -.->|"<Image> src\nNEXT_PUBLIC_ADMIN_URL"| Admin
    Web -->|"SSR fetch\nAPI_INTERNAL_URL (http://api:8080)"| Api

    Api --> DB
    Admin --> DB

    Api -->|"tour sync + excursions"| Viator
    Api -->|"hotel listings"| Geoapify
    Api -->|"city summaries"| Wikipedia
    Api -->|"daily USD rates"| Frankfurter
```

**One Postgres, two Go binaries, no separate schemas.** `api` and `admin`
are built from the same module (`backend/cmd/api`, `backend/cmd/admin`),
share every `internal/*` package, and both run `database.Migrate`/`Seed`
against the same tables — there's no admin-only or API-only schema. See
CLAUDE.md's "One Go module, two binaries" section.

**nginx is the only port meant to be public.** Its three `location` blocks
(`nginx/nginx.conf`) forward by path prefix: `/api/` → `api:8080`,
`/admin/` and `/uploads/` → `admin:9033` (catalog-photo uploads live on the
admin container, not the api one — see below), everything else → `web:3000`.
`docker-compose.yml` still publishes `api`/`admin`/`web`'s own ports too,
which is a local-dev convenience (direct access while debugging) — a real
deployment would drop those and go through nginx only.

**Two different "API base URL"s, because the frontend runs in two places.**
A Server Component fetch happens *inside* the `web` container, where
`localhost:8080` doesn't resolve to anything — it needs the compose service
name (`API_INTERNAL_URL=http://api:8080`). A Client Component fetch (or an
`<Image>` src) happens in the *visitor's* browser, which only knows the
outside address (`NEXT_PUBLIC_API_URL`/`NEXT_PUBLIC_ADMIN_URL`, both
`localhost:*` in dev). Mixing these up is the single most common way this
stack silently breaks in dev — see `frontend/lib/api.ts`'s comment and
CLAUDE.md's "Frontend data flow" section.

**Two upload namespaces, deliberately not unified.** Client avatars are
written by the `api` container to its own volume and served from
`api`'s own `/uploads/*` route (bypasses nginx's `/uploads/` rule, which
points at `admin`). Catalog photos (tour/experience/journal) are uploaded
through GoAdmin's file-picker to the `admin` container's volume, and *that*
is what nginx's `/uploads/` location actually reaches. Full rationale:
CLAUDE.md's "File uploads: two separate namespaces" section.

## Backend background jobs

Two jobs run once at process start (`cmd/api/main.go`), each in its own
recovered goroutine so a panic in one can't take the HTTP server down —
neither is a recurring cron/ticker, so a rate table or tour catalog only
refreshes on the next process restart/redeploy:

- **Viator tour sync** — for each configured city, upserts its top-rated
  products into `tours` by slug (idempotent; a product already synced skips
  the network entirely). Skipped with a log line, not an error, when
  `VIATOR_API_KEY` is unset — existing rows are left as-is.
- **Exchange-rate refresh** — one fetch to frankfurter.app's ECB reference
  feed, upserted into `exchange_rates`. A failed fetch leaves the
  last-known table in place; only a first boot with no network connectivity
  leaves it empty.

Three other external calls happen synchronously, per-request, and are
in-process-cached (`internal/cache.TTLCache`, see #14) rather than
scheduled: Viator excursions search (6h), Geoapify hotel search (6h), and
Wikipedia city summaries (24h) — all keyed by city name.

## Auth

No server-side session or cookie. `POST /auth/register`/`login` issue a JWT
embedding the client id and a `token_version` snapshot; every other
authenticated route requires `Authorization: Bearer <token>` and re-checks
that version against the account's current one on every request — the only
way a token is revoked before its natural expiry (password change,
"sign out everywhere"). Full endpoint-level detail: `docs/API.md`.

## Localized content

`Tour`/`Experience`/`JournalPost` store all translatable text as one JSONB
`translations` column (`{ "<locale>": { "<field>": ... } }`); non-catalog UI
copy lives in the separate `content_blocks` table instead, fetched by the
frontend as a whole tree via `GET /messages/:locale`. Both flatten to
English when a locale/field is missing. Full design rationale:
`docs/i18n-jsonb-content-design.md`.
