# API Reference

Base URL: `http://localhost:8080` (or through nginx at `http://localhost`).
All routes below are under `/api/v1` except `/uploads/*`, which is served
from the API's own root (see `README.md`'s file-upload gotcha).

Every response is `application/json; charset=utf-8`. An error response is
always `{ "error": "<message>" }` with a non-2xx status — there's no
per-field validation-error structure, just one string.

## Auth

`POST /auth/register` and `POST /auth/login` return a JWT; every other
authenticated route expects it as `Authorization: Bearer <token>`. There's
no refresh-token flow — a token is valid until it expires or its account's
`token_version` is bumped (password change, `POST /me/logout-all`), whichever
comes first.

## Locale (`?locale=`)

Every catalog endpoint (Tour/Experience/JournalPost, and anything that
embeds one) accepts `?locale=<code>`. Resolution order: `?locale=` query
param → first `Accept-Language` subtag → `en`. Unknown codes fall back to
`en`. Supported codes: `en`, `ru`, `lv` (`GET /i18n/locales` returns this
list programmatically). Each translated field falls back to `en`
independently if missing in the target locale — a response is never
"half in English" at the object level, only per field.

## Currency (`?currency=`)

Every endpoint that returns a `priceCents` field (top-level or nested under
a `tour` key) accepts `?currency=<ISO code>`. Absent or unrecognized code →
`USD` at rate 1 (never a 400). A recognized non-USD code converts
`priceCents` in place and adds a `"currency"` field to that object. Rates
come from `GET /exchange-rates`.

## Rate limits

A `429` always carries `{ "error": "..." }` with a message telling the
caller to wait. Limits are per client IP (`r.RemoteAddr`, already
RealIP-resolved) except where noted:

| Endpoint | Cooldown |
|---|---|
| `POST /auth/register`, `POST /auth/login` | ~12s per IP (~5/min) |
| `POST /auth/google` | 3s per IP |
| `POST /inquiries` | 60s per IP, plus 60s per email address |
| `POST /newsletter` | 60s per IP |
| `POST /me/avatar` | 3s per **client** (authenticated identity, not IP) |
| `PUT /me/password` | 3s per client, **only after a wrong current-password guess** — a correct change is never throttled |

`POST /me/bookings` and the city-proxy endpoints (`/cities/*`) are
deliberately unthrottled — see the comments in `bookings.go` / the #21 audit
note in `docs/` history for why.

---

## Auth

### `POST /auth/register`
Rate-limited (12s/IP).

Body:
```json
{
  "fullName": "Jamie Rivera",
  "email": "jamie@example.com",
  "password": "traveler123",
  "travelers": 2,
  "preferences": ["beach", "culture"]
}
```
- `fullName`: letters only, ≤160 chars.
- `password`: 8–72 chars.
- `travelers`: 1–12; out-of-range silently resets to `2` (not an error).
- `preferences`: filtered to the 6 valid keys (`beach|mountain|city|culture|safari|wellness`); unknown values are dropped, not rejected.
- `turnstileToken`: the Cloudflare Turnstile token from the form's widget, see "Captcha" under Forms below.

201 → `{ "token": "<jwt>", "client": Client }`. `409` if the email is already
registered. `422` for a validation failure (name/email/password format) or a
failed captcha.

### `POST /auth/login`
Rate-limited (12s/IP). Body: `{ "email": "...", "password": "..." }`.
200 → same `{ token, client }` shape as register. `401` for
either a wrong password or an unknown email — the two are indistinguishable
by design (both timing- and message-matched, see the `dummyPasswordHash`
comment in `auth.go`) to prevent email enumeration.

### `POST /auth/google`
Rate-limited (3s/IP). Body: `{ "code": "<authorization code>" }`, the one-time
code Google's popup flow (`initCodeClient`, `ux_mode: popup`) returns to the
browser. The server redeems it at Google's token endpoint (client id and
secret, `redirect_uri` = the request's `Origin` header, falling back to the
site origin), then verifies the returned ID token (signature against Google's
keys, audience, issuer, expiry, verified email). Resolution: an account already
linked to that Google `sub`
signs in; else an account with the same email is **linked and its password
disabled** (all earlier sessions are revoked); else a new account is created
(2 travelers, no preferences, no usable password).
200 → `{ token, client }` (sign-in or link), 201 → same shape (new account).
`401` invalid, expired or already used code, `403` Google email not verified,
`409` the email belongs to an account linked to a different Google account,
`422` missing code, `502` Google could not be reached or refused our own client
config (logged server-side), `503` when `GOOGLE_CLIENT_ID` or
`GOOGLE_CLIENT_SECRET` is not configured.

### `GET /auth/me`
Auth required. 200 → the current `Client` (with `preferences` preloaded).
404 if the account was deleted since the token was issued.

**Client shape** (also returned by register/login/me/google; `passwordHash`, `tokenVersion` and `googleSub` are never serialized, `googleLinked` is derived):
```json
{
  "id": 1,
  "fullName": "Jamie Rivera",
  "email": "jamie@example.com",
  "travelers": 2,
  "avatarUrl": "",
  "googleLinked": false,
  "preferences": [{ "id": 1, "clientId": 1, "key": "beach" }],
  "createdAt": "...", "updatedAt": "..."
}
```

---

## Profile (`/me/*`, all require auth)

### `POST /me/avatar`
Multipart form, field name `avatar`, ≤5MB. Content-type is sniffed from
the file's bytes, not trusted headers/filename — accepted: jpeg/png/webp/gif.
Rate-limited (3s/client). 200 → `{ "avatarUrl": "<absolute PUBLIC_API_URL URL>" }`.
`422` for an unsupported type, `400` for oversize/missing file.

### `DELETE /me/avatar`
Resets to no avatar. 200 → `{ "avatarUrl": "" }`.

### `PUT /me/password`
Body: `{ "currentPassword": "...", "newPassword": "..." }`. `newPassword`
must be 8–72 chars. On success, invalidates every other outstanding token
for the account (bumps `token_version`) and returns a **fresh** token so the
caller isn't logged out by its own request: 200 →
`{ "status": "ok", "token": "<jwt>" }`. `401` on a wrong current password
(rate-limited 3s/client on this failure path only).

### `POST /me/logout-all`
No body. Invalidates every token for the account, including the one used to
call this. 200 → `{ "status": "ok" }`.

### `GET /me/wishlist`
200 → array of `WishlistItem`, each with its `tour` localized/currency-converted:
```json
[{ "id": 1, "clientId": 1, "tourId": 3, "createdAt": "...", "tour": { "...Tour fields..." } }]
```

### `POST /me/wishlist/{tourID}`
No body. 201 → `{ "status": "ok" }`. Idempotent — re-adding an already-wishlisted tour is not an error.

### `DELETE /me/wishlist/{tourID}`
200 → `{ "status": "ok" }` whether or not the item existed.

### `GET /me/trips`
200 → array of `TripHistoryEntry` (same nested-`tour` shape as wishlist), ordered by `visitedOn DESC`. Trips are staff-assigned in the admin panel — there's no self-serve "mark as visited".

### `POST /me/bookings`
Not rate-limited (see above). Body:
```json
{ "tourId": 3, "travelers": 2, "startDate": "2026-12-01" }
```
- `travelers`: 1–12 → `422` outside that range.
- `startDate`: `YYYY-MM-DD`, must not be in the past → `422`.
- `tourId`: must exist → `404`.

`PriceCents` is snapshotted as `tour.priceCents * travelers` at creation time
and never recomputed. 201 → the created `Booking` (with localized/converted nested `tour`). `409` if the client already has a booking for that exact tour+date (unique index).

### `GET /me/bookings`
200 → array of `Booking`, soonest `startDate` first.

**Booking shape:**
```json
{
  "id": 5, "clientId": 1, "tourId": 3, "tour": { "...": "..." },
  "travelers": 2, "startDate": "2026-12-01", "status": "pending",
  "priceCents": 45800, "createdAt": "..."
}
```
`status` is one of `pending | confirmed | cancelled`, changed by staff (confirmed) or the client (cancelled) — never client-settable directly.

### `POST /me/bookings/{bookingID}/cancel`
No body. Only the owning client can cancel their own booking (404 for anyone else's `bookingID`, not 403 — doesn't confirm the id exists). `409` if already cancelled, `422` if the trip's start date has passed. 200 → the updated `Booking`.

---

## Catalog (public, no auth)

### `GET /tours`
Query params:
- `featured=true` — only tours with `featured: true`.
- `sort` — one of `price_asc | price_desc | rating | popular`; anything
  else (including absent) sorts `featured DESC, rating DESC`.

200 → array of `Tour`, localized + currency-converted.

### `GET /tours/{slug}`
200 → one `Tour`. 404 if the slug doesn't exist.

**Tour shape** (`translations` never serialized directly — flattened onto the top level per locale):
```json
{
  "id": 3, "slug": "santorini-caldera-abc123", "durationDays": 5,
  "priceCents": 45800, "rating": 4.8, "reviewCount": 213,
  "photoUrl": "https://...", "featured": true,
  "bookingUrl": "https://www.viator.com/tours/...",
  "gallery": ["https://..."], "lat": 36.4, "lng": 25.4, "category": "beach",
  "title": "...", "country": "...", "groupType": "...", "summary": "...",
  "highlights": ["..."], "included": ["..."], "excluded": ["..."],
  "itinerary": [{ "day": 1, "title": "...", "description": "..." }],
  "meetingPoint": "...", "whatToBring": ["..."], "faqs": [{ "q": "...", "a": "..." }],
  "createdAt": "...", "updatedAt": "..."
}
```
Tour content (`title`/`country`/`summary`/etc.) is **English-only in every
locale** — it's synced live from Viator, which has no per-locale copy (see
CLAUDE.md). `category` is one of the 6 fixed ids (`beach|mountain|city|culture|safari|wellness`).

### `GET /tours/{slug}/postcard.pdf`
Renders a one-page branded PDF (photo, blurb, reminders, QR back to the tour
page). Served as `Content-Disposition: attachment`. 404 if the slug doesn't
exist.

### `GET /experiences`
200 → array of `Experience` (id/slug/isNew/photoUrl + localized title/location/priceLabel), ordered `isNew DESC, id ASC`. No currency conversion (no priceCents field — `priceLabel` is a display string, e.g. "from $40").

### `GET /journal`
200 → array of `JournalPost` (id/slug/publishedAt/photoUrl + localized title/excerpt/body), ordered by `id ASC`.

---

## City data (public, no auth)

### `GET /cities/{city}/summary`
Wikipedia REST summary for the city name, cached 24h in-process. 200 →
```json
{ "title": "...", "description": "...", "extract": "...", "thumbnailUrl": "...", "wikipediaUrl": "..." }
```
`502` if Wikipedia is unreachable/404s.

### `GET /cities/{city}/experiences`
Real Viator excursions for the city (resolved via Viator's destination search, then a product search). `503` if `VIATOR_API_KEY` isn't configured. `404` if the city doesn't resolve to a Viator destination. `502` on a Viator API failure.

### `GET /cities/{city}/hotels`
Hotel roster near the city from Geoapify Places (`category=accommodation.hotel`, 20km radius, top 12), cached 6h per city. `503` if `GEOAPIFY_API_KEY` isn't configured. No live pricing/rating — Geoapify is a places index, not a booking site. 200 → `{ "hotels": [Hotel] }`:
```json
{
  "hotelId": "...", "name": "...", "address": "...", "lat": 0, "lng": 0,
  "website": "https://...", "provider": "geoapify"
}
```
No photo field: Geoapify has none, and the API no longer scrapes hotel sites for `og:image` (that fetch added seconds on a cold cache and covered ~8% of hotels). The frontend shows a curated stock photo per card (`frontend/lib/hotel-photos.ts`).

### `GET /hotels/{hotelID}/redirect`
Query params: `website` (must be `https://...` or it's ignored) or `name`
(fallback: a Booking.com name search). `302` redirect. `400` if neither is
usable. This is an intentional open-redirect-shaped endpoint — see the `#21`
audit comment in `hotels.go` for the accepted-risk reasoning (only ever
called with a URL this same API just returned).

---

## i18n & content

### `GET /i18n/locales`
200 → `{ "locales": ["en","ru","lv"], "default": "en" }`.

### `GET /messages/{locale}`
Returns the entire `content_blocks` table as a nested
`{ namespace: { key: value } }` tree for `next-intl`, falling back to `en`
per key. `Cache-Control: public, max-age=300`. Unknown `{locale}` silently
serves `en`'s tree, never a 404.

### `GET /exchange-rates`
200 → `{ "base": "USD", "rates": { "EUR": 0.92, ... }, "updatedAt": "<RFC3339>" }`. Refreshed daily from the ECB reference feed (`internal/currency`); `updatedAt` is omitted if the table is empty.

---

## Forms (public, no auth, spam-guarded)

Both endpoints below share the same anti-spam shape: a hidden `website`
honeypot field (any non-empty value silently returns success without
writing a row, so bots aren't tipped off), a per-IP cooldown, and the captcha
below.

### Captcha (Cloudflare Turnstile)
`POST /auth/register`, `POST /inquiries` and `POST /newsletter` also take
`"turnstileToken": "<token>"` from the form's Turnstile widget. When the server
has `TURNSTILE_SECRET_KEY` set, the token is verified with Cloudflare's
Siteverify before anything else is validated or written (after the honeypot on
the two forms that have one, so a bot that fills it costs no verification). A
missing, invalid, expired or already used token is
`422 {"error":"captcha check failed, please try again"}`; a token is
single-use and lives 5 minutes. If Cloudflare cannot be reached, or refuses our
own secret, the request is let through and the problem is logged
(`turnstile: ...`), so a problem on their side never blocks sign-ups. Without
`TURNSTILE_SECRET_KEY` the check is off and the field is ignored.
`POST /auth/login` is deliberately not covered (it has its own 12s/IP limit).

### `POST /inquiries`
Body: `{ "name": "...", "email": "...", "message": "...", "tourId": 3, "website": "", "turnstileToken": "..." }` (`tourId` optional).
- `name`: letters only, ≤160 chars. `message`: 10–2000 chars, `<`/`>` stripped.
- Extra spam heuristic: a link in `name`, or ≥3 link-like strings in `message` → `422`.
- Cooldown: 60s per IP **and** 60s per email address (whichever trips first).

201 → the created `Inquiry` (or the honeypot's faked-success `{"status":"ok"}`).

### `POST /newsletter`
Body: `{ "email": "...", "website": "", "turnstileToken": "..." }`. 60s/IP cooldown. A duplicate email
returns the same `201 {"status":"ok"}` as a fresh signup — the response
never reveals whether an address was already subscribed.

---

## Static uploads

`GET /uploads/avatars/<file>` — served straight off disk by the API
container itself (not through nginx), always at an absolute
`PUBLIC_API_URL`-prefixed URL. Catalog photos (tour/experience/journal) are
a **separate** namespace served by the `admin` container — see CLAUDE.md's
"File uploads: two separate namespaces" section; nothing under
`/api/v1` serves those.

## Health

### `GET /api/v1/healthz`
No auth, no rate limit. 200 → `{ "status": "ok" }`. Used by the `api`
service's own Docker healthcheck.
