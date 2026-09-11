# Checkpoint — 2026-09-11

Audit + same-day fix pass on `travel-agency`. Full findings and fix status
(with live-verification notes) live in `docs/audit-report.html` — this file
is the terse, git-friendly version for the repo/team.

## State at end of day

- `main`: all of today's work merged, up to `f5993f8`.
- `dev`: kept in sync via PR #4/#5, no divergent work sitting there right now.
- CI (`.github/workflows/ci.yml`) live and green on `main`.
- Local dev stack (`docker-compose.yml`) healthy, rebuilt from scratch at
  least twice today to verify fixes against an empty DB.

## PRs merged today

| # | Branch | What |
|---|---|---|
| 3 | `fix/audit-findings` | 8 audit fixes (below) |
| 4/5 | `main`⇄`dev` sync | branch housekeeping, no code changes |
| 6 | `ci/main-gate-and-smoke` | CI trigger scoping + dead-migration fix (e2e job added then removed same PR) |

## Fixes shipped (PR #3)

Commit hashes are on `main`; each was verified live, not just read, before
being called done — see `audit-report.html` for the actual repro output.

1. **`e854a7e`** — `?sort=popular` 500 (`ambiguous column "review_count"`).
   Dropped the dead JOIN, sort directly on `tours.review_count`/`rating`.
2. **`92dedf8`** — local-reviews subsystem removed entirely (both handlers,
   both routes, `Review` model, `langdetect` package + dep). It was clobbering
   the Viator-synced `tours.rating` on every local review post, and confirmed
   dead: no frontend caller left after the earlier Viator refactor.
3. **`a9529ab`** — graceful shutdown (`SIGINT`/`SIGTERM` → `srv.Shutdown`) +
   `safeGo()` recover wrapper on the two background goroutines
   (Viator sync, exchange-rate refresh).
4. **`a188354`** — SSRF guard on `fetchOGImage` (hotel `website` field is
   OSM-sourced, i.e. untrusted): https-only, dial-level block on
   loopback/private/link-local IPs (covers DNS rebinding too), capped
   redirects.
5. **`39ee8f1`** — `JWT_SECRET` now `log.Fatal`s outside `development`
   instead of warn-and-continue on the known dev value. New `APP_ENV`
   (defaults `development`) gates it.
6. **`60d4bd6`** — CI added (see below).
7. **`b154d61`** — rate limiting on `/auth/login` + `/auth/register`
   (~12s/attempt per IP). The `middleware.RealIP` half of the original
   finding turned out to already be fixed (nginx already scrubs
   `X-Forwarded-For`) — verified live before touching anything.
8. **`0116f44`** — the 6 `react-hooks/set-state-in-effect` eslint errors.
   Only 2 of 6 were genuinely `useSyncExternalStore` cases
   (`session.ts`, `currency-switcher.tsx`); the other 4 got fixes matching
   their actual shape (derive-at-render, React's "adjust state on prop
   change" pattern, moving DOM-free logic out of an effect). `npm run lint`:
   6 errors → 0 (6 pre-existing `<img>`/unused-var warnings untouched).

## Fixes shipped (PR #6)

- **`a005a12`** — removed `widenReviewRating()`, a leftover manual
  `ALTER TABLE reviews` migration from before PR #3 deleted the `Review`
  model. Harmless on an already-provisioned DB (table still physically
  there), but crashed `api` on any **fresh** database
  (`relation "reviews" does not exist`) — caught by booting the stack from
  an empty volume while building the CI smoke job, not by inspection.
- CI: `pull_request` trigger scoped to `branches: [main]` (was unscoped).
  Matches the intended flow — push straight to `dev` triggers nothing, a PR
  into `main` (from `dev` or a `fix/*` branch) is the gate before a Hetzner
  deploy.
- An `e2e` job (full `docker compose up --wait` + `e2e/smoke.mjs`) was added
  then removed same PR at the user's call — not needed yet. `e2e/smoke.mjs`
  itself is untouched and still runnable by hand.

## CI as it stands

`.github/workflows/ci.yml`, two jobs, triggered on push to `main` and on any
PR targeting `main`:

- **backend**: `go build` / `go vet` / `gofmt -l` / `go test ./...`
  (Go version from `go.mod`).
- **frontend**: `npm ci` / `npm run lint` / `npm run build` (Node 22).

Test inventory (6 tests total, all pure unit — no DB/network):
`auth.TestIssueAndParse`, `auth.TestHashAndCheckPassword`,
`currency.TestConvert`, `pdf.TestRender` + `TestRenderSkipsUnreachablePhoto`,
`config.TestResolveJWTSecret`, `httpapi.TestRateLimitMiddleware` (the last
two are new today, first tests ever in `config`/`httpapi`).

## Still open (not touched today)

From the audit, in priority order:

- **#7 (biggest one)** — tests for bookings/currency/auth handlers (#53).
  Needs a DB-backed test setup for `httpapi`; deliberately deferred.
- Bug 6 — duplicate bookings, no unique index.
- Bug 7 — password >72 bytes → 500 instead of 422.
- Bug 8 — user-enumeration via login timing.
- Bug 9 — orphaned avatar files on disk.
- Bug 10 — JSON-LD injection via unescaped `JSON.stringify` in
  `dangerouslySetInnerHTML`.
- Security: `/api/v1/translate` open, no auth/limit.
- Security: JWT in `localStorage`, 7-day TTL, no rotation/revocation.
- Quality: `localized()` marshal-per-request overhead; half-wired i18n
  (`SupportedLocales = ["en"]` vs `en/ru/lv` routes); `AutoMigrate` +
  manual DDL in the prod path; the 6 pre-existing eslint warnings
  (documented `<img>` workaround + 1 unused var).
- Dead code: email-verification fields with no verify flow
  (`EmailVerified`/`VerificationToken`/`randomToken()`).
- `e2e` CI job — parked, not forgotten (see above).

## Non-issue today

`/destinations` briefly looked broken locally mid-session — turned out to be
Docker Desktop networking state left over from a lot of throwaway
verification containers/networks in this session, not an app bug. A full
Docker restart fixed it; confirmed no related code change was needed.
