# Staging environment

A second, isolated copy of the stack at `https://staging.farhaven.cloud`,
on the same Hetzner VPS as prod, sharing only nginx (the one thing already
bound to ports 80/443) and the Docker network — not the database, not the
JWT secret, not the uploaded files. Prod stays untouched by anything done
in staging.

## Why one VPS instead of a second server

Matches the project's scale (a course project, not a company with a real
infra budget) — a second server is another #4-sized purchase. The
isolation that actually matters (data, secrets, containers) is still real:
`docker-compose.staging.yml` runs `staging-db`/`staging-api`/
`staging-admin`/`staging-web` as entirely separate containers with their
own volumes and their own `STAGING_POSTGRES_PASSWORD`/`STAGING_JWT_SECRET`
(`deploy/.env.staging.example`). Only nginx's routing and the underlying
host's CPU/RAM are shared.

## One-time setup (in order)

This is how staging was first created, from `/root/farhaven`. Since CD was
introduced it is built from its own checkout, `/root/farhaven-staging`, created
by `deploy/bootstrap-cd.sh`; see `docs/deploy.md`.

1. **DNS**: add an `A` record for `staging` pointing at the same IP as the
   existing `farhaven.cloud` / `www` records (same registrar/DNS panel used
   for those). Propagation is usually minutes, occasionally longer.
2. **Cert is automatic** — the reverse proxy is Caddy (`Caddyfile` at repo
   root, see `docs/tls.md`), which issues and renews its own Let's Encrypt
   certs per domain listed in the Caddyfile with no manual step and no
   proxy downtime. Add the new `server_name`-equivalent block to the
   Caddyfile (once DNS above has propagated) and recreate the `nginx`
   service (still the compose key, image is Caddy) — it picks up the new
   domain on its own.
3. **Create `.env.staging`** from `deploy/.env.staging.example`, filling in
   fresh random values (`openssl rand ...`, same commands as prod's
   `.env`) — never reuse prod's `POSTGRES_PASSWORD`/`JWT_SECRET`.
4. **Bring the stack up**:
   ```
   docker compose -f docker-compose.staging.yml --env-file .env.staging \
     -p travel-agency-staging up -d --build
   ```
   `-p travel-agency-staging` names this as its own Compose project so
   `docker compose ps`/`down` for prod and staging never collide, while
   `docker-compose.staging.yml`'s own `networks.default.external: true`
   still attaches every staging container to prod's `travel-agency_default`
   network so nginx (in the *other* project) can reach `staging-api`/
   `staging-web`/`staging-admin` by name. **Requires prod's stack (and that
   network) to already be running** — bring prod up first if it's ever both
   down at once.
5. Visit `https://staging.farhaven.cloud` — should look identical to prod,
   with its own empty/seeded database.

## Redeploying staging after a code change

Automatic: every push to `dev` that passes CI redeploys staging (see
`docs/deploy.md`). Staging is built from its own checkout,
`/root/farhaven-staging` (branch `dev`), not from `/root/farhaven`.

Manual fallback, e.g. while CI is down. Run on the VPS; it is the same script
CI calls, so it validates, locks and health-checks the same way:

```
git -C /root/farhaven-staging fetch -q origin
/root/farhaven/deploy/deploy.sh staging "$(git -C /root/farhaven-staging rev-parse origin/dev)"
```

## What's deliberately NOT done here

- **No separate CI gate for staging**: `.github/workflows/ci.yml` runs on
  every push to `dev` and `main`, and the `deploy` job needs it green before
  it ships to either environment (see `docs/deploy.md`).
- **No public-facing difference from prod** (same login page, same admin
  panel path) — if staging ends up needing to be kept out of search
  engines/randos, the cheapest add-on is nginx `auth_basic` on the staging
  server block, not attempted here since it wasn't asked for.
- **Viator/Geoapify keys are shared with prod** if you copy them into
  `.env.staging` (see that file's comment) — both are read-only third-party
  lookups (sandbox tour data, free-tier hotel search), so there's no
  data-integrity reason to provision separate keys.
