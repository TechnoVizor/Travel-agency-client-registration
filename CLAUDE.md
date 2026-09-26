# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this is

Farhaven: an independent information site that lists tours from Viator and
links out to Viator to book. It is **not** a travel agency: it sells nothing,
takes no bookings and no payments, and runs no tours. Marketing pages + client
registration/login (for a wishlist), a REST API, and a GoAdmin back office.

**Positioning rule (set 2026-09-26, keep it):** never add copy, legal text or
features that say or imply Farhaven organises, sells, guarantees, refunds or
supports a trip (no deposits, cancellation tiers, "vetted guides", 24/7
support, own reviews, company history or stats, fake contact details). The only
booking action is the outbound link to the tour's `bookingUrl`
(`rel="noopener noreferrer sponsored"`), and the footer carries the disclosure.
The affiliate/role wording lives in the `content_blocks` seed
(`backend/internal/database/seed_content_blocks.go`, en/ru/lv).

Stack, run
instructions, and the API surface are in `README.md` — read that first for
the "how do I start this" basics. `CONTRIBUTING.md` has the branch model and
checks-before-pushing. This file is the "how is it built" layer on top.

Stack: Next.js 16 (App Router) / React 19 / Tailwind v4 · Go (chi, GORM) ·
PostgreSQL · GoAdmin · Docker Compose · nginx.

## Commands

Full stack (prod-shaped, rebuilds images): `docker compose up --build`

Dev with hot reload — **web and api only**, not admin (see gotcha below):
```
docker compose -f docker-compose.yml -f docker-compose.dev.yml up
```

Re-run migrate+seed only (idempotent, safe anytime): `make seed`, or
`docker compose exec api /app/api --seed-only`

Backend vet + unit tests: `make test`, or from inside the running container
(guaranteed to have the module cache regardless of host setup):
```
docker exec travel-agency-api-1 sh -c "cd /app && go vet ./... && go test ./..."
```
Single test: add `-run TestHashAndCheckPassword ./internal/auth/... -v`.
gofmt check: `docker exec travel-agency-api-1 sh -c "cd /app && gofmt -l ."`

Frontend lint/typecheck — **host has no `node_modules`** (see gotcha below),
always go through the container:
```
docker exec travel-agency-web-1 sh -c "cd /app && npx eslint ."
docker exec travel-agency-web-1 sh -c "cd /app && npx tsc --noEmit"
```

Add a dependency:
- npm: `docker exec travel-agency-web-1 npm install <pkg>` (writes host
  `package.json`/lock via the bind mount, installs into the named volume),
  then `docker restart travel-agency-web-1` so `next dev` picks it up.
- Go: `docker exec travel-agency-api-1 sh -c "cd /app && go get <pkg> && go build ./..."`
  — `air` auto-rebuilds and re-runs AutoMigrate+seed after.

Rebuild admin after touching `backend/internal/adminpanel/*` — restart alone
does **not** pick this up, see gotcha below:
```
docker compose -f docker-compose.yml -f docker-compose.dev.yml build admin
docker compose -f docker-compose.yml -f docker-compose.dev.yml up -d --no-deps admin
```

DB shell: `docker exec travel-agency-db-1 psql -U travel -d travel_agency`
(user is `travel`, not `postgres`).

Regenerate the `en.json` offline-fallback snapshot after any
`content_blocks` change (namespaces, keys, values):
```
curl localhost:8080/api/v1/messages/en | node -e "let d='';process.stdin.on('data',c=>d+=c).on('end',()=>{require('fs').writeFileSync('frontend/messages/en.json', JSON.stringify(JSON.parse(d),null,2)+'\n')})"
```

## Architecture

### One Go module, two binaries
`backend/cmd/api` (REST API, :8080) and `backend/cmd/admin` (GoAdmin back
office, :9033) share every package under `backend/internal/*` — same
`models`, same `database.Migrate`/`Seed`, same Postgres. There's no separate
admin-only schema or API-only schema; changing a GORM model affects both.

### The core design: JSONB translations, not per-language columns
Tour, Experience, and JournalPost each have one `translations` JSONB column
shaped `{ "<locale>": { "<field>": <string|array|object> } }` — no per-locale
tables or columns, no `title_en`/`title_es`. There used to be plain
`title`/`country`/`group_type`/etc columns duplicating the "en" values as a
migration-era read fallback; **those are gone** (dropped in a Postgres
migration, not just removed from the Go struct) — `translations` is now the
only source for that content. If you're tempted to add a plain string column
back for convenience, don't; extend the translations map or add a real
non-localized column (like `Category` on Tour) instead.

The backend flattens per-request in `httpapi/i18n.go`:
- `resolveLocale(r)`: `?locale=` query param, then `Accept-Language`, then
  `defaultLocale` ("en"). Falls back to "en" for anything not in
  `SupportedLocales`.
- `localized(model, tx, locale)`: marshals the model to a map, overlays the
  requested locale's translation fields (each field independently falls back
  to "en" if missing in the target locale) on top. This is what every
  catalog handler (`GET /tours`, `/tours/:slug`, `/experiences`, `/journal`)
  returns.
- `withLocalizedTour(item, tour, locale)`: same idea, but for a response that
  embeds a *translated* model as a nested field — `WishlistItem.tour`. **Any new endpoint that `Preload()`s Tour,
  Experience, or JournalPost as a nested field must go through this, not a
  raw `writeJSON(item)`** — the deprecated columns used to paper over this
  mistake (a raw preload still had *something* in `tour.title`); now that
  they're gone, skipping the flatten step means the nested object's
  translated fields are silently empty. This exact bug shipped once
  (wishlist/trip-history titles disappeared) and was caught by hand, not by
  a type error — `go build` has no way to catch it.

`SupportedLocales` (`backend/internal/httpapi/i18n.go`) and `routing.locales`
(`frontend/i18n/routing.ts`) are two independent hardcoded lists — adding a
locale means updating both, plus seeding `translations["<code>"]` /
`content_blocks` rows for it. Full rationale and the phased rollout plan:
`docs/i18n-jsonb-content-design.md` (P0–P7 shipped: `en`/`ru`/`lv` are all
live, with a header `LanguageSwitcher` next to `CurrencySwitcher`
(`frontend/components/site/language-switcher.tsx`); ignore the doc's `es`
placeholder example). One deliberate gap: Tour content stays English-only
in every locale, because it's synced live from Viator (`seed_viator_tours.go`,
still using the locale-less `en()` wrapper) rather than hand-curated —
`localized()`'s per-field fallback to "en" means this degrades gracefully
rather than erroring, but a tour's title/summary/itinerary will read in
English even on `/ru` or `/lv`. `destinations.cities[].city` (a
`content_blocks` value) is also kept in English in every locale on purpose:
it doubles as the `?where=` filter value matched against that English
`tour.title`/`tour.country`, so translating it would silently break the
destination-browsing filter for ru/lv visitors.

### Currency conversion is a second flatten step, easy to miss the same way
Every `priceCents` is stored in USD. `httpapi/currency.go` converts it at
response time from `?currency=` (default USD, rate 1) via two helpers that
mirror `localized()`/`withLocalizedTour()` above: `priceInto(m, code, rate)`
rewrites a top-level `priceCents` in place, and `nestedTourPriceInto(m, code,
rate)` does the same for a response's embedded `tour` object (wishlist,
trip-history, booking — same shape `withLocalizedTour` produces).
**Any new endpoint returning a `priceCents` field, top-level or nested, must
call one of these** — this exact bug shipped once (currency switcher updated
the header but not the profile page's wishlist totals, fixed in commit
`854f49e`) because the first pass only wired `priceInto` into some handlers and
missed the ones that share the nested-tour shape. Rates themselves come from `GET /exchange-rates`
(`models.ExchangeRate`, refreshed once at boot from frankfurter.app's ECB
feed — not a recurring job, see `docs/architecture.md`).

Non-catalog UI copy — nav, footer, buttons, empty states, error strings,
everything that isn't Tour/Experience/JournalPost content — lives in the
`content_blocks` table instead: one row per `(namespace, key)`, same
`{ "<locale>": value }` shape, seeded in
`backend/internal/database/seed_content_blocks.go`. The frontend fetches the
whole tree once via `GET /messages/:locale` and consumes it through
`next-intl` (`useTranslations(namespace)` client-side,
`getTranslations(namespace)` in Server Components) — `frontend/messages/en.json`
is a committed offline fallback for when the API is unreachable, not a
source of truth; regenerate it after any `content_blocks` edit (command
above). Structured values (arrays, objects) come back via `t.raw(key)`;
counts use ICU plural syntax.

All the seed functions in `backend/internal/database/seed_content_*.go`
follow the same shape: a Go literal of content, upserted onto rows *by slug*
every boot (`Updates(...)` after a `Where("slug = ?", …)`), so the seed stays
the single source of truth for this data in dev — editing a tour's copy
means editing the seed file, not the live DB (unless via the admin panel,
see below). Tour ratings/review counts are the one exception to this
seed-file pattern: `Tour.Rating`/`Tour.ReviewCount` are Viator's own synced
numbers (`SyncViatorTours`), not local content — there's no
`seed_reviews.go`/local review pool backing them, and no per-tour
review-composer UI either.

Any component that calls `useTranslations()` (the client hook from
`"next-intl"`) must itself be a Client Component (`"use client"`) — not
because of that call in isolation, but because Next only allows a Server
Component to be rendered *from* a Client Component's own module tree, never
imported *into* one. `TourCard` and `WishlistButton` had to be converted for
exactly this reason (they get rendered from the profile page, which is a
Client Component). `getTranslations()` is the equivalent for Server
Components/`generateMetadata` and cannot be used the other way around.

Every route's `generateMetadata` goes through `pageMeta()`
(`frontend/lib/seo.ts`) for canonical/hreflang/OpenGraph/Twitter — copy an
existing page's `generateMetadata` rather than hand-rolling one; it's what
keeps `alternates.languages` correct once a second locale exists. JSON-LD
(`components/seo/json-ld.tsx`) and `app/sitemap.ts`/`app/robots.ts` (root
`app/`, not `app/[locale]/` — the middleware matcher already excludes
`.xml`/`.txt`) follow the same "one already-wired example to copy" model.

### Admin panel (GoAdmin) is a static binary, not hot-reloaded
Unlike `api` and `web`, the dev overlay (`docker-compose.dev.yml`) doesn't
touch `admin` — it always runs the `runtime` stage image built from
`backend/Dockerfile`. **Restarting the container re-runs the same stale
binary; it does not rebuild.** After editing anything under
`backend/internal/adminpanel/`, you must rebuild the image and recreate the
container (commands above) — this fails silently otherwise (no error, the
old behavior just keeps running).

Tour/Experience/JournalPost admin forms have no per-locale editor — that's
explicitly deferred in the design doc as a "later nicety". Instead each form
has one raw "Translations (JSON)" textarea bound directly to the
`translations` column (`db.JSON` + `form.TextArea` in
`backend/internal/adminpanel/panel.go`); GoAdmin has a `db.JSON` type
constant but it's otherwise unused in this codebase, easy to miss if you're
grepping for a pattern to copy.

### File uploads: two separate namespaces, don't unify them
Client avatars and catalog photos (tour/experience/journal `photo_url`, set
via the admin image-picker) are deliberately **not** the same upload path:
- Avatars: `POST /me/avatar` writes to the `api` container's own
  `./uploads/avatars` (the `api-uploads` volume), served by the API's own
  `r.Handle("/uploads/*", ...)` route, and the URL handed back to the
  frontend is always an **absolute** `PUBLIC_API_URL + /uploads/avatars/...`
  (`publicAPIURL()` in `httpapi/me.go`) — i.e. it bypasses nginx entirely by
  design.
- Catalog photos: uploaded through GoAdmin's file-picker widget, written to
  the `admin` container's own `./uploads` (`admin-uploads` volume,
  `PUBLIC_ADMIN_URL + /uploads/... `, `photoURLFilter` in
  `adminpanel/panel.go`). nginx's own `location /uploads/` (`nginx.conf`)
  forwards to `admin`, not `api` — so this is the only one of the two that's
  reachable through the nginx `:80` entry point at all.

Both hosts are separately allow-listed in `next.config.ts`'s `<Image>`
`remotePatterns`. If you ever need a photo to be reachable through nginx,
route it through the admin path, not the avatar one.

### Vendored components — don't free-edit them
`components/magicui/dock.tsx` is vendored from Magic UI upstream (comment at
the top says so) and kept close to the original on purpose so it can be
re-synced later. Site-specific behavior goes through `className`/props from
its wrapper (`components/site/site-dock.tsx`), not by editing the vendored
file. If a future vendored component shows up, follow the same split.

### `PhotoPlate`'s skeleton loader — two gotchas already hit once each
`components/photo-plate.tsx` (used by `TourCard`, `journal-card`,
`experience-card`) shows a shimmering placeholder until the image loads.
Two things about it are easy to break by "simplifying":
1. The skeleton's fade-out lives on its **own sibling `<span>`**, layered on
   top of the `<Image>`, not on the image itself. An earlier version put the
   load-fade `opacity` transition on the same element as the hover-scale
   `transform`, sharing one `transition-property` list — that made the
   existing hover-zoom noticeably less smooth. Keep them on separate
   elements/transitions.
2. The `ref` callback checks `img.complete` on mount (`if (img?.complete) setLoaded(true)`)
   in addition to the `onLoad` handler. A cache-hit image (revisited page,
   prefetch already warmed it) can finish loading before React ever attaches
   the `onLoad` listener, so without the `.complete` check the image gets
   stuck permanently invisible.

### Category taxonomy is a positional coupling, not a shared source
`Tour.Category` is one of 6 fixed ids: `beach|mountain|city|culture|safari|wellness`.
The *same* 6 ids/order back three independent things: the backend column,
frontend `PREFERENCE_OPTIONS` (`frontend/lib/types.ts`, used at
registration), and the `destinations.categories` content-block string array
(labels only, zipped onto `PREFERENCE_OPTIONS` by index in
`components/home/category-strip.tsx`). There's no single canonical
id→label table. Reordering, adding, or removing a category means updating
all three in lockstep or the category chips silently show the wrong label
for the wrong id — there's a `ponytail:` comment on the zip site flagging
this.

### Google sign-in: redeem the code, verify the ID token, then it is just our JWT
Our own styled button (`components/forms/google-button.tsx`) opens Google's
popup authorization-code flow (Google Identity Services `initCodeClient`, scope
`openid email profile`). The browser gets a one-time `code` and posts it to
`POST /auth/google`; `internal/auth/google_code.go` redeems it at Google's token
endpoint (needs `GOOGLE_CLIENT_SECRET`, a real secret, api env only; the
`redirect_uri` must be the origin of the page that opened the popup, so the
handler passes the request's `Origin` header, falling back to `WEB_ORIGIN`),
then `internal/auth/google.go` verifies the returned ID token (RS256 against
Google's JWKS cached 1h; `aud` = `GOOGLE_CLIENT_ID`, `iss`, `exp`,
`email_verified`) and the answer is the same `{ token, client }` as a password
login. The first version used Google's own rendered button and the ID token
directly; it was replaced because that button is an iframe with a fixed 40px
height, 400px max width and Google's font, so it cannot follow the site design. Account resolution lives in `httpapi/google.go`: by `google_sub`, else
by email, else a new account. **Linking to an existing password account
disables its password** (random-token hash plus a `token_version` bump)
because registration does not verify email, so a pre-registered password
would otherwise outlive the real owner's first Google sign-in; there is no
password reset, so that account is Google-only afterwards.
`Client.MarshalJSON` adds `googleLinked`, which hides the change-password
section on the profile page. `GOOGLE_CLIENT_ID` (api env) and
`NEXT_PUBLIC_GOOGLE_CLIENT_ID` (web build arg, inlined at build time) are the
same public value; unset hides the button and makes the endpoint answer 503.
The endpoint also answers 503 while `GOOGLE_CLIENT_SECRET` is unset, but the
button still shows (the web build only knows the client id), so set both
together. Origins to register in Google Cloud Console: `http://localhost`,
`http://localhost:3000`, staging, apex and `www`, no redirect URIs. The two
i18n keys `forms.continueWithGoogle` and `forms.googleDemoToast` are dead but
left in place (the content seed is upsert-only). Design and rationale:
`docs/superpowers/specs/2026-09-20-google-login-design.md`.

### Analytics (GA4) is consent-gated and prod-only
`components/site/analytics.tsx` loads Google Analytics only when
`NEXT_PUBLIC_GA_MEASUREMENT_ID` is set (production build only, from
`docker-compose.prod.yml`; staging and dev leave it unset so their traffic never
reaches the real property) **and** CookieYes reports consent for its
`analytics` category (`hasAnalyticsConsent` in `lib/cookieyes.ts`). No consent
means no request to Google at all. Withdrawing consent sets Google's
`ga-disable-<ID>` flag, so collection stops without a reload. The published
`/cookies` and `/privacy` copy (`legal.cookiesSections`, `legal.privacySections`)
describes exactly this: if analytics ever changes (another tool, advertising),
update that copy and the CookieYes dashboard before shipping it. The `analytics`
category and the `_ga`, `_ga_*` cookies live in the CookieYes dashboard, not in
this repo: without the category there, `categories.analytics` is never true and
GA never loads (a safe failure, but no data).

### Captcha (Cloudflare Turnstile) on the sign-up, contact and newsletter forms
`frontend/components/forms/turnstile.tsx` (`useTurnstile`) runs the widget **on
demand**: nothing loads with the page, the Cloudflare script and challenge start
inside the submit handler (`await captcha.solve()`), because the newsletter form
sits in every page's footer and nobody should run a third-party challenge just
for opening the site. The widget is invisible unless Cloudflare needs a click
(`appearance: "interaction-only"`, floating slot so an empty one never adds
spacing to a form). The one-time token goes in the body as `turnstileToken`;
`httpapi/turnstile.go` `humanCheck` verifies it through `internal/turnstile`
(Siteverify) at the top of `handleRegister`, `handleCreateInquiry` and
`handleCreateNewsletterSubscriber`, after the honeypot on the last two.
**Fail open on purpose:** Cloudflare unreachable, or rejecting our own secret,
lets the request through and logs `turnstile: ...` (a rejected token is a 422);
locking every sign-up out over an outage or a config typo costs more than a few
bots. Login is not covered (its own 12s/IP limit). Config: `TURNSTILE_SITE_KEY`
(public, web build arg `NEXT_PUBLIC_TURNSTILE_SITE_KEY`) and
`TURNSTILE_SECRET_KEY` (api only); **set both or neither**: a secret without the
site key rejects every form, because the forms then send no token. Cloudflare's
test keys work on any domain (site `1x00000000000000000000AA` always passes,
`2x00000000000000000000AB` always fails; secret `1x0000000000000000000000000000000AA`
passes, `2x0000000000000000000000000000000AA` fails). The cookie and privacy
copy (`legal.cookiesSections`, `legal.privacySections`) names Turnstile and
Cloudflare; the widget's hostnames are configured in the Cloudflare dashboard,
not in this repo.

### Frontend data flow
Server Components read the catalog through `frontend/lib/catalog.ts`
(`revalidate: 60s`; every read falls back to `frontend/lib/seed-data.ts`'s
`FALLBACK_*` arrays if the API is unreachable, so pages never hard-fail —
but that fallback is English-only static data, not a locale-aware mirror).

`frontend/lib/api.ts` splits the API base in two, because "browser-reachable"
and "reachable from inside the web container" are different addresses:
- `API_URL` (`NEXT_PUBLIC_API_URL`): what the browser calls, also feeds
  `next.config.ts`'s `<Image>` `remotePatterns`.
- `API_BASE`: on the server, `API_INTERNAL_URL` (the compose service name,
  `http://api:8080`) — `localhost:8080` is unreachable from inside the `web`
  container. Get this env var wrong (or forget to *recreate*, not just
  restart, the web container after changing it) and SSR fetches silently
  fail, falling through to the seed-data fallback.

Auth session (JWT + client object) lives in `localStorage` under
`farhaven.token`/`farhaven.client` (`frontend/lib/session.ts`), read via
`useSession()`. There's no server-side session/cookie — every authenticated
page is a Client Component that redirects to `/login` once it knows
`client === null`. Wishlist membership is a separate small context
(`frontend/lib/wishlist-context.tsx`) synced against the API once a session
exists.

### Design system
Monochrome-first palette in `frontend/app/globals.css`
(`--ink`/`--ink-muted`/`--ink-body`/`--rausch`/`--surface-soft`/`--hairline`
etc. — `--rausch` *equals* `--ink`, i.e. the "brand color" token is
deliberately black; the one intentional color accent in the whole site
lives in `components/home/cta-band.tsx`). One global rule gives every
interactive element a focus ring automatically:
`:where(a,button,summary,[tabindex]):focus-visible { outline: 2px solid var(--ink); ... }`.
If you override `focus-visible` locally, you must supply a replacement ring
— `focus-visible:outline-none` with nothing else is a bug, not a style
choice (shipped once in `SearchBar`, keyboard nav had zero visible focus on
those buttons).

Custom one-off animations are Tailwind v4 `@utility` blocks paired with
their own `@keyframes`, with a `prefers-reduced-motion` fallback — see
`reveal-up` (scroll-triggered entrance, uses `animation-timeline: view()`),
`loading-bar`, `skeleton-shimmer`. Follow that pattern for a new CSS-only
effect instead of reaching for `motion`/Framer.

### Frontend dev-environment quirks
- `frontend/node_modules` lives in a Docker **named volume**, not
  bind-mounted — the host has no `node_modules` at all, so host-run
  `tsc`/`eslint`/`next build` will fail to resolve imports. Always run
  through `docker exec travel-agency-web-1 ...`.
- The dev overlay forces `next dev --webpack` (not the Turbopack default)
  plus `WATCHPACK_POLLING=1`, because Turbopack has no polling watcher and
  Windows bind mounts don't deliver inotify events into the container —
  without this, file edits never trigger a rebuild. Don't switch back to
  Turbopack for dev without re-verifying file-watching still works.
- `frontend/CLAUDE.md` (just `@AGENTS.md`) and `frontend/AGENTS.md` are
  auto-generated and re-added by `next dev` itself (a framework-version-drift
  warning, unrelated to this file) — don't hand-edit or delete them; Next's
  own tooling expects them committed as-is.

## Testing

Two committed Playwright scripts live in `e2e/` (own `package.json`, runs
from the host, not a container — see `e2e/README.md`): `smoke.mjs` (a
read-only route sweep, light/dark, jank probe) and `booking.mjs` (`#54`,
register → reserve → check in profile → cancel). Neither runs in CI yet
(`make e2e` / `make e2e-booking` locally against a running stack) — wiring
either into `.github/workflows/ci.yml` needs a working Viator sandbox key
first, since both hit a real synced tour (`/tours/santorini-caldera`); see
`#41` (secrets).

Backend: `internal/httpapi` has real handler tests backed by a real
Postgres (`bookings_test.go`, `currency_test.go`, `auth_test.go`,
`me_test.go`, `middleware_test.go` — needs `TEST_DATABASE_URL`, see
CONTRIBUTING.md), plus `internal/auth`, `internal/currency`,
`internal/cache`, and `internal/pdf` each have their own unit tests.
Everything else is covered by `go vet`/`go build`. Frontend: `npm run lint`
currently has 4 pre-existing `react-hooks/set-state-in-effect`
errors-as-warnings in `site-header.tsx`, `count-up.tsx`, `session.ts`, and
`wishlist-context.tsx` — known, not yet fixed; check the file list before
assuming a lint failure you see is "the same 4 as always".
