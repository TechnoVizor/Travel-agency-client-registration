# Checkpoint — 2026-09-13

Continuation of the 2026-09-11 audit: worked the "still open" list in
priority order (agreed with the user: security/blast-radius first, then
the biggest test-debt item, then dead code, stopping short of the
i18n/perf/architecture items and explicitly skipping the e2e CI job).

## State at end of day

- `main`: all of today's work merged, up to `0ed1348`.
- `dev`: kept in sync (fast-forwarded after each merge), no divergent work.
- CI green on `main`; backend job now also runs a `postgres:16-alpine`
  service (needed for the new DB-backed handler tests).
- Local dev stack rebuilt and live-verified after every change (api +
  admin containers recreated from source multiple times today).

## PRs merged today

| # | Branch | What |
|---|---|---|
| 9 | `fix/audit-findings-batch2` | 5 remaining LOW-severity audit bugs (6-10) |
| 10 | `fix/jwt-token-revocation` | JWT revocation via `token_version` |
| 12 | `chore/gitguardian-ignore-tests` | `.gitguardian.yaml`, landed on `main` first |
| 11 | `test/bookings-auth-currency-handlers` | Priority #7: DB-backed handler tests |
| 13 | `chore/remove-dead-translate-endpoint` | Removed `/translate` (dead, not hardened) |
| 14 | `chore/remove-email-verification-ghost-fields` | Removed dead `EmailVerified`/`VerificationToken` |

## Fixes shipped (PR #9 — bugs 6-10)

1. **`78d5aa4`** — duplicate bookings. Partial unique index
   `ux_bookings_client_tour_date` on `(client_id, tour_id, start_date)`
   excluding cancelled rows; `handleCreateBooking` maps the violation to
   409. Cancel-then-rebook still works (index excludes `status <> 'cancelled'`).
2. **`0229692`** — password > 72 bytes crashed with 500 (bcrypt's hard
   limit). Bounded 8-72 in `handleRegister`/`handleChangePassword`,
   mirrored client-side (`passwordByteLength` via `TextEncoder`, not
   `.length` - matters for multibyte passwords) with new i18n copy.
3. **`06c1cd7`** — user-enumeration via login timing. A login against a
   nonexistent email now still runs a bcrypt compare against a fixed dummy
   hash, so both branches cost the same wall-clock time.
4. **`e22bdb9`** — orphaned avatar files. Upload and reset now delete the
   previous file from disk after the DB write succeeds.
5. **`c96c57a`** — JSON-LD injection. The single `JsonLd` helper (used by
   layout/tour/journal) now escapes `<`/`>`/`&`/line-separators before
   `dangerouslySetInnerHTML`.

All verified live against the dev stack (curl smoke tests), not just read:
duplicate booking 201-then-409, 73-byte password 422, login timing ~0.1s
both branches, avatar 404-after-replace.

## Fixes shipped (PR #10 — JWT revocation)

**`a1b5c7a`** — asked the user minimum-fix vs full httpOnly-refresh-cookie
redesign; went with the minimum (real UX/effort tradeoff, not silently
picked). `Client.TokenVersion` embedded in every JWT's `tv` claim, checked
against the DB on every `requireAuth` call. Bumped on password change
(response carries a fresh token so the request isn't self-logged-out) and
a new `POST /me/logout-all` + "Sign out of all devices" button on the
profile page. TTL left at 7 days on purpose - revocability was the actual
gap, not TTL length. `auth.Issuer.Issue`/`Parse` signatures now carry
`(id, tokenVersion)`.

## Fixes shipped (PR #11 — priority #7, DB-backed tests)

The item every prior pass explicitly deferred ("the biggest one"; `internal/httpapi`
had zero handler tests before this). `main_test.go`: `TestMain` opens a
real Postgres (`TEST_DATABASE_URL`, falls back to the dev stack's own DSN),
runs `database.Migrate` once; `newTestServer(t)` hands each test its own
rolled-back transaction, so it's safe to point at the live dev DB - a
plain `go test ./...` with no reachable DB skips these individually
instead of failing. 24 cases: auth (register/login/me/change-password/
logout-all, incl. token_version revocation), bookings (create/list/cancel,
incl. bug-6 dedup + cancel-then-rebook), currency (`currencyOf`/`priceInto`/
exchange-rates). CI backend job gained a `postgres:16-alpine` service.

Caught two real bugs while writing the tests: an `int` vs `float64` type
mismatch in an assertion, and exchange-rate fixtures colliding with rows
the live api container's own background refresh job had already seeded
(fixed by upserting fixtures, same pattern `currency.Refresh` uses).

**GitGuardian side-quest** (PR #12, landed on `main` first): their
"Generic Password" detector flags ANY line with `password` (substring,
case-insensitive) + `:` or `=` + a quoted string - JSON literal, Go
struct-literal field, and even a plain `const testPassword = "x"`
declaration all trigger it equally, regardless of content. Three
restructuring attempts each got flagged on the next matching line;
`.gitguardian.yaml` with `ignored_paths` didn't help either even after
merging to `main` (their hosted GitHub App apparently doesn't honor that
file the way the `ggshield` CLI does). What actually worked: the user
dismissed the specific incidents directly on dashboard.gitguardian.com,
then a PR close/reopen forced a fresh check-run that came back clean.

## Fixes shipped (PR #13 — dead `/translate` endpoint)

Investigated instead of just rate-limiting per the audit's LOW-severity
suggestion: `translateApi.translate` was defined in the frontend but never
called anywhere. It only ever backed a per-review "Translate" toggle on
the local-reviews UI, and that whole UI was already removed in the Sep 11
pass (bug 2, review-composer removal). Deleted `translate.go` whole,
the route, the frontend wrapper, and 11 orphaned `tour` namespace i18n
keys the same dead UI owned. Matches the audit's own "ideal" fix (remove
the endpoint) rather than the "minimum" (rate-limit + cache).

## Fixes shipped (PR #14 — dead email-verification fields)

`Client.EmailVerified`/`VerificationToken` were set on register but never
checked anywhere - no verify endpoint, no email send, no gate on
unverified accounts. Building the real feature needs an email-sending
integration the project doesn't have yet, so removed the ghost fields
instead of half-implementing around them: the two Go struct fields
(+ dropped DB columns via the existing `dropDeprecatedColumns`
mechanism), the frontend `Client.emailVerified` type, and two orphaned
GoAdmin "Verified" list/form fields that would have 500'd
`/admin/info/clients` once the column was gone.

## Still open (not touched today)

In priority order, agreed with the user:

- **Half-wired i18n** — `SupportedLocales = ["en"]` on the backend while
  the frontend routes `/en`/`/ru`/`/lv` (next-intl scaffold from the Sep
  6-7 i18n migration). RU/LV pages currently silently serve EN content.
  Real fix is either add `ru`/`lv` to `SupportedLocales` + seed real
  translations, or pull the `/ru`/`/lv` routes off the frontend until
  content exists - both are real work, not a quick patch. Tied to the
  user's own earlier call to defer adding locales "whenever we actually
  add languages" (2026-09-06) - flagged again but deliberately not
  started.
- **`localized()` per-request marshal overhead** — marshals/unmarshals to
  a string on every catalog request; `/tours` does ~170 JSON round-trips
  per call. Also why `priceCents` comes off as `float64` (a workaround,
  not a design choice). Fix is typed DTO structs, marshal once. Perf debt,
  not urgent at current traffic.
- **`AutoMigrate` + manual DDL in the prod path** — plus a half-adopted
  `golang-migrate` that was never finished. Works fine at the current
  scale (1 replica); fragile if that changes. Pick one: finish
  `golang-migrate` and drop `AutoMigrate` from the prod path, or keep
  `AutoMigrate` and accept it's dev-only tooling that happens to run in
  prod too.
- **6 pre-existing eslint warnings** — 5× `<img>` (deliberate TripAdvisor
  hotlink-protection workaround, already documented) + 1 unused `to` in
  `search-calendar.tsx:117`. Cheapest item left; `<img>` ones get an
  `eslint-disable-next-line` + comment, the unused var just gets deleted.
- **`e2e` CI job** — parked, not forgotten, explicitly out of scope for
  this round per the user. Working design exists from the Sep 11 pass if
  it's wanted back.

## Non-issue today

Nothing unexpected - no environment gotchas beyond the two logged in
project memory (a `git stash` across a branch switch briefly reintroduced
pre-fix code from the wrong base; a struct-field removal needed a
follow-up `gofmt -w` that a truncated verification run missed the first
time, caught by CI). Both fixed same-session, no lasting damage.
