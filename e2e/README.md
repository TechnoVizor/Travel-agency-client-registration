# e2e

Browser smoke sweep for the Farhaven web app. Standalone (own `package.json`,
its own `node_modules`) — it drives a real browser over HTTP and imports no app
code, so it runs from the **host**, not inside a container.

## Setup (once)

```
npm --prefix e2e install
npm --prefix e2e run setup      # downloads Chromium (~130 MB)
```

## Run

Bring the stack up first (`docker compose -f docker-compose.yml -f docker-compose.dev.yml up`),
then:

```
npm --prefix e2e run smoke          # against http://localhost:3000
BASE_URL=http://localhost npm --prefix e2e run smoke   # against the nginx entrypoint
```

or `make e2e` from the repo root.

## What `smoke.mjs` checks

For every public route, in **light and dark** theme:

- page loads (`2xx`, or the styled 404 for an unknown path)
- no `pageerror` / `console.error` (asset 404s filtered out)
- the right theme class is on `<html>`
- no fixed/sticky near-fullscreen pointer-catching layer over the content
  (the "nothing clicks" regression class)
- a representative in-page navigation actually navigates

Then a wheel-scroll jank probe on `/`, `/journal`, `/destinations` — fails if
frames pile up (`>50 ms` more than 3×, or a `>150 ms` stall) or the page
didn't scroll.

Exit code is non-zero on any failure. `E2E_CHROME=/path/to/chrome` overrides
the bundled browser.

Not a full flow suite yet (no auth, booking, forms) — those are the TODO for
`#54`.
