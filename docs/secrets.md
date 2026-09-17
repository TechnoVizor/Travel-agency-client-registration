# Secrets

What secrets this project has, where each one lives per environment, and how
to rotate one. Audited 2026-09-17: no `.env*` file has ever been committed
(`git log --all --diff-filter=A --name-only | grep '\.env$'` is empty) and
`.gitignore` covers `.env`, `.env.local`, `.env.*.local`, `*.env`.
`.gitguardian.yaml` runs secret-pattern scanning on top of that as a second
line of defense (its one ignore rule is for `password`-shaped test fixture
fields in `*_test.go`, not a real exception).

## Inventory

| Secret | Used by | Local dev | Production (VPS) |
|---|---|---|---|
| `POSTGRES_PASSWORD` | db, api, admin | fixed dev value in `docker-compose.yml` | random, in server-root `.env` |
| `JWT_SECRET` | api | dev fallback `dev-secret-change-me` (`backend/.env.example`) | random, in server-root `.env` — api refuses to start without it once `APP_ENV != development` |
| `VIATOR_API_KEY` | api (tour sync, excursions) | optional, sandbox base URL | optional, prod base URL — endpoints 503 without it, nothing crashes |
| `GEOAPIFY_API_KEY` | api (hotel listings) | optional | optional — same 503-not-crash behavior |

No secret is required by the frontend build — `NEXT_PUBLIC_*` vars
(`frontend/.env.example` is empty on purpose) are public origins, not
credentials, and are fine to bake into the image.

## Where each one is provisioned

- **Local dev**: `backend/.env.example` documents every var with a working
  dev default or an explanation of what breaks if it's left blank. Copy it
  to `backend/.env`; nothing here is sensitive enough to matter if it leaked
  (it's `localhost`-only and the JWT secret is a known placeholder API
  refuses to accept outside dev).
- **Production**: `deploy/.env.prod.example` is the template; the filled-in
  version lives only as a root `.env` file on the VPS itself (read
  automatically by `docker compose` for `${VAR}` substitution in
  `docker-compose.prod.yml`), never in git. Generate values with
  `openssl rand -base64 24` (Postgres) / `openssl rand -hex 32` (JWT) per the
  comments in the example file.
- **CI**: no secret is currently consumed by `.github/workflows/ci.yml` — the
  backend test job runs against a throwaway `postgres:16-alpine` service
  container with a fixed test-only password, and the e2e job (the one thing
  that would need `VIATOR_API_KEY`) is deliberately not wired in yet (see
  `ci.yml`'s trailing comment and `#41`'s sibling gap noted below). If/when
  that job is added, add the key as a **GitHub Actions repository secret**
  (Settings → Secrets and variables → Actions), referenced as
  `${{ secrets.VIATOR_API_KEY }}` in the workflow — never as a plain env
  default in the yaml.

## Rotating a secret

1. Generate a new value (commands above).
2. SSH to the VPS, edit the root `.env` in place.
3. `docker compose -f docker-compose.yml -f docker-compose.prod.yml up -d`
   — compose only recreates the containers whose resolved config actually
   changed (db/api/admin here; web/nginx don't reference these vars so they
   won't restart).
4. Rotating `JWT_SECRET` invalidates every issued client JWT — every logged
   in client is signed out and has to log back in. There's no session store
   to also clear (`frontend/lib/session.ts` just holds a token that will now
   fail verification).
5. Rotating `POSTGRES_PASSWORD` needs steps 2-3 done atomically (db and
   api/admin all read it from the same `.env`) — a partial restart with the
   old password still live in one container and the new one in another will
   surface as connection-refused errors in that container's logs until the
   rest catch up.

## Known gap

Wiring `e2e/booking.mjs`/`smoke.mjs` into CI needs a Viator **sandbox** key
as a GitHub secret first (see `CLAUDE.md`'s Testing section and `#41`'s
board note) — tracked, not done here, since the e2e CI job itself is out of
scope for this ticket (`ci.yml` explicitly defers it).
