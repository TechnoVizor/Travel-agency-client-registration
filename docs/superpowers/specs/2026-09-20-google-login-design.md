# Google sign-in

Date: 2026-09-20. Status: implemented and live; amended the same day (see
Amendment).

## Amendment (2026-09-20, after the first release)

The flow described below (Google's own rendered button returning an ID token)
shipped, but the button had to go back to the site's own design, and Google's
button is an iframe (fixed 40px height, 400px max width, Google's font) that
cannot be styled. It was replaced by our own button driving the popup
**authorization-code flow**: the browser gets a one-time `code`,
`POST /auth/google` takes `{ "code" }` instead of `{ "credential" }`, and the
server redeems the code at Google's token endpoint (`GoogleCodeExchanger`, needs
the client secret, `redirect_uri` = the request's `Origin`), then verifies the
returned ID token with the same `GoogleVerifier`. Account resolution, the
linking policy, the errors and the model are unchanged. New env
`GOOGLE_CLIENT_SECRET`, server only. Everything below that mentions the
rendered button, its `renderButton` options or "no client secret" describes the
first version.

## Goal

Replace the demo `GoogleButton` stub (a toast saying Google sign-in is not
available) with a working "Continue with Google" on the login and register
forms. A successful Google sign-in ends exactly like a password login: our own
JWT plus the `Client`, stored with `saveSession`.

## Decisions

- **Flow.** The Google Identity Services (GIS) button returns an ID token to a
  JS callback, the backend verifies it and issues our JWT. Only the public
  Client ID is needed: no client secret, no redirect URI. Rejected: a custom
  button with the popup code flow (needs a secret on the server and a code
  exchange), and the full redirect flow (redirect URIs per environment,
  state/cookie handling, handing the JWT back to the SPA).
- **Button.** Google's own rendered button (an iframe), not our styled `Button`.
- **Existing password account, same email: link it and disable the password.**
  Registration does not verify email, so keeping the password would let
  whoever pre-registered someone else's email keep access after that person
  signs in with Google. Linking replaces the password hash with a hash of a
  random token and bumps `token_version`, which kills every earlier session.
  The project has no password reset, so the account is Google-only afterwards.
- **New Google accounts** get defaults: 2 travelers, no preferences, no usable
  password.

## Non-goals

One Tap, the Google avatar (it would need `lh3.googleusercontent.com` in
`next.config.ts` `remotePatterns`), setting a password on a Google account,
unlinking Google, choosing preferences at first sign-in, a nonce (the ID token
lives 1h and there is no cookie session, so no CSRF surface).

## Backend

### Model

`models.Client.GoogleSub *string`, tagged `gorm:"size:255;uniqueIndex"` and
`json:"-"`. NULL for password accounts (a Postgres unique index allows many
NULLs). AutoMigrate adds it, additive only. `Client.MarshalJSON` adds
`googleLinked` (`GoogleSub != nil`) on top of the existing fields; one place, so
register, login, me and google responses all carry it.

### Verifier: `internal/auth/google.go`

`auth.NewGoogleVerifier(clientID, jwksURL string) *GoogleVerifier`. Production
passes `https://www.googleapis.com/oauth2/v3/certs`; tests pass an httptest
URL, so no interface is needed.
`Verify(ctx, credential) (GoogleClaims, error)` returns `Sub`, `Email`, `Name`.

- Uses `golang-jwt/jwt/v5` (already in `go.mod`): `WithValidMethods(RS256)`,
  `WithAudience(clientID)`, `WithExpirationRequired()`, `WithLeeway(1m)`.
  Also checks `iss` is `accounts.google.com` or `https://accounts.google.com`,
  and requires non-empty `sub` and `email`. `email_verified` must be true,
  otherwise the typed error `ErrEmailUnverified`.
- Keys: the JWKS is fetched with a 5s-timeout `http.Client`, turned into
  `*rsa.PublicKey` per `kid`, and cached in the existing `cache.TTLCache` for
  1h. An unknown `kid` forces one refetch, at most once per minute, so a flood
  of garbage tokens cannot hammer Google.
- `ponytail:` fixed 1h TTL instead of honoring `Cache-Control`, and no
  single-flight on concurrent refetch. Upgrade if Google's rotation window or
  traffic ever makes either matter.

### Endpoint: `POST /api/v1/auth/google`

Body `{"credential": "<ID token>"}`. Registered under `/auth` in `router.go`
behind `rateLimitMiddleware(googleIPLimiter, 3s)`. Handler in
`httpapi/google.go`. Email is lowercased. Resolution:

1. A client with `google_sub = sub` exists: sign in.
2. Otherwise a client with that email exists:
   - its `google_sub` is already set (a different Google account): 409
     "this email is linked to a different Google account".
   - else link it with one guarded UPDATE:
     `google_sub = sub, password_hash = <hash of random token>,
     token_version = token_version + 1 WHERE id = ? AND google_sub IS NULL`.
     Zero rows affected means it was linked meanwhile, so resolve again.
     Reload the client afterwards so the issued token carries the new
     `token_version`.
3. Otherwise create: `FullName` from the sanitized Google name, `Travelers`
   2, no preferences, random-token password hash, `GoogleSub` set. A unique
   violation (two first sign-ins racing) means resolve once more.
4. Respond through `issueAndRespond` with preferences preloaded as in login:
   201 for a created account, 200 otherwise.

Name sanitizing: keep only runes matching `[\p{L} .'-]`, collapse spaces, trim,
cut to `nameMaxLength`. If nothing is left, apply the same to the email local
part, then fall back to "Traveler". This is sanitizing, not the register-style
reject, because a Google display name can legitimately contain digits or emoji;
the "no markup" rule of `isValidName` still holds for what gets stored.

Errors: 503 when `GOOGLE_CLIENT_ID` is unset (the server's verifier is nil, the
same pattern as Viator and Geoapify), 422 missing credential, 401 verification
failed (one generic message, no detail leaked), 403 unverified email, 409 as
above, 502 Google's signing keys could not be fetched (not the
caller's fault, so not a 401), 500 database.

A password login against a Google account fails with the existing generic
"incorrect email or password" (the random hash never matches), so the
timing-safe behavior is unchanged. Registering with a Google account's email
returns the existing 409.

### Config

`Config.GoogleClientID` from `GOOGLE_CLIENT_ID` (not a secret), passed through
`ExternalAPIs` to `Server.google`, which stays nil when the value is empty.

## Frontend

- `authApi.google(credential)` in `lib/api.ts`. `Client.googleLinked?: boolean`
  in `lib/types.ts`; optional because sessions already in localStorage lack it
  and are treated as false.
- `components/forms/google-button.tsx` is rewritten:
  - Loads `https://accounts.google.com/gsi/client` lazily through a
    module-level promise (one script tag). Calls
    `google.accounts.id.initialize` once, with a module-level callback ref
    (Google's docs say to call it once), then `renderButton` into a ref div:
    `type: standard`, `text: continue_with`, `shape: rectangular`,
    `size: large`, `logo_alignment: left`, theme `outline` (`filled_black` in
    dark mode via `resolvedTheme`), `width` = min(container width, 400),
    `locale` = `useLocale()`. It renders again on a theme or locale change.
    The container keeps a 40px min-height to avoid layout shift.
  - The callback runs `authApi.google`, then `saveSession`,
    `toast.success(t("loginDoneTitle"))` and `router.push("/")`. On failure
    `toast.error` with the server message, or `t("submitError")`.
  - Renders nothing, neither the button nor the "or" divider, when
    `NEXT_PUBLIC_GOOGLE_CLIENT_ID` is unset. The divider therefore moves out of
    `login-form.tsx` and `register-form.tsx` into this component.
  - `ponytail:` the width is measured at render time, not on window resize.
- Profile page: hide `ChangePasswordForm` when `client.googleLinked`.
- i18n: no new keys (errors reuse `forms.submitError` and the server text).
  `forms.continueWithGoogle` and `forms.googleDemoToast` become unused and are
  left in place: the seed is upsert-only, so deleting them from the seed would
  not remove the rows and the regenerated `en.json` would still contain them.

## Configuration and rollout

**Google Cloud Console (the user does this).** One project. OAuth consent
screen: External, app name, support email, authorized domain `farhaven.cloud`,
scopes `openid email profile` only (no sensitive scopes, so no verification
review), publishing status **In production** (in Testing only listed test users
can sign in). OAuth client: type Web application, Authorized JavaScript
origins `http://localhost`, `http://localhost:3000`,
`https://staging.farhaven.cloud`, `https://farhaven.cloud`,
`https://www.farhaven.cloud`, no redirect URIs. One client serves every
environment.

**Environment.** One variable, `GOOGLE_CLIENT_ID`. `docker-compose.yml` gives
it to `api` as `GOOGLE_CLIENT_ID` and to `web` as the build arg and env
`NEXT_PUBLIC_GOOGLE_CLIENT_ID`, both as `${GOOGLE_CLIENT_ID:-}`. The same goes
into `docker-compose.staging.yml` (a standalone file) and the dev overlay's
`web` env; the prod overlay inherits from the base by map merge.
`frontend/Dockerfile` gets the matching `ARG`/`ENV` and
`deploy/.env.prod.example` gets `GOOGLE_CLIENT_ID=`. Locally the value goes in
the root `.env`.

**Server.** `/root/farhaven/.env` (prod) and `/root/farhaven/.env.staging`
(staging) each get `GOOGLE_CLIENT_ID=<id>`. That is a write on the VPS: the
user runs it with `!`, or explicitly lets the assistant do it over SSH. While
the variable is missing the button is hidden and the endpoint answers 503.

**Order.** Code to `dev` (CI, staging deploy), put the ID in `.env.staging`,
redeploy staging (`web` rebuilds because `NEXT_PUBLIC_` is inlined at build),
sign in with a real Google account on staging, then set the prod `.env` and
merge `dev` into `main`. Unlike a `Caddyfile` change, staging exercises all of
this.

## Testing

- `internal/auth/google_test.go`, table-driven, with its own RSA key and an
  httptest JWKS server: valid token; wrong `aud`; wrong `iss` while both
  allowed `iss` values pass; expired; `email_verified` false
  (`ErrEmailUnverified`); bad signature; unknown `kid` causes one refetch and
  is then rejected; a rotated key is picked up after the refetch.
- `internal/httpapi/google_test.go`, DB-backed on the existing rolled-back
  transaction harness (`newTestServer`, then set `s.google` to a verifier
  pointed at the test JWKS): create; repeat sign-in by `sub`; link (password
  login fails afterwards, a token issued before linking is rejected by
  `requireAuth`, the response token works); 409 for a different `sub`; 503
  when unconfigured; 401 for garbage; 403 for an unverified email.
- Not covered by an automated test: the retry after two first sign-ins race,
  because the single-transaction harness cannot run parallel connections. It
  relies on the unique index plus the retry code path.
- Manual on staging with a real Google account, since GIS cannot be automated:
  new account, existing password account being linked, dark theme, `ru` and
  `lv` button text.
- Frontend: `npm run lint` and `npm run build` in CI, no new test tooling.
- Docs: `docs/API.md` (the endpoint) and a `CLAUDE.md` paragraph (why linking
  disables the password, the env var, the origins).

## Risks

- The site has a cookie banner (CookieYes) and the GIS script sets Google
  cookies. It is loaded only on the login and register pages, not sitewide.
- Ad blockers or tracking protection can stop the GIS button from rendering;
  password login keeps working.
- A consent screen left in Testing looks like a broken feature to everyone who
  is not a listed test user.
- Linking disables the password with no way back, since there is no reset
  flow. Intended; revisit if a reset flow is ever built.
