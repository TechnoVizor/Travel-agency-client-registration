# Checkpoint — 2026-09-25

Two threads today: a Lighthouse pass on https://farhaven.cloud/ru (shipped), and
a diagnosis of why the first open of a tour/destination page is slow (analysed
and planned, **not implemented yet**; pick up from "Next: tour-page latency").

## State at end of day

- `main` and `dev` both at `438dd35`, CI green, deployed to staging and prod.
- Commits: `e482829` (SEO origin/canonical), `438dd35` (perf + a11y).
- Nothing half-done in the working tree. (The author has a local, uncommitted
  `.gitignore` line for `docker-compose.override.yml`; ignore it.)

## Lighthouse pass (shipped)

Measured on prod, `/ru`, Lighthouse 13.5 (simulated mobile 4G / desktop preset):

| | Before | After |
|---|---|---|
| Accessibility | 95 | 100 |
| SEO | 92 | 100 |
| Best Practices | 100 | 100 |
| Performance, desktop | 80 | 90 |
| Page weight, desktop | 24 MB | 5.3 MB |
| CLS | 0 | 0 |
| Performance, mobile | 64 | 65 median (runs 86 / 64 / 65) |

What changed and why:

- **SEO.** `NEXT_PUBLIC_SITE_URL` was never passed to the web build, so every
  canonical / hreflang / OG URL / sitemap entry / JSON-LD id in prod said
  `http://localhost:3000`. Now a build arg + env in `docker-compose.prod.yml` and
  `docker-compose.staging.yml`; `frontend/Dockerfile` defaults to localhost so dev
  builds keep working. `pageMeta` (`frontend/lib/seo.ts`) is now async and
  canonicalises each locale to itself (it used to point every locale at the English URL).
- **Hero** (`components/home/hero.tsx`). The first poster (`next/image`, `priority`,
  q60) is the only thing fetched at first paint. Other slides and every `<video>` mount
  after `load` + idle; the next clip is warmed once videos are on. Desktop clips were
  re-encoded 1920x1080 -> 1280x720 CRF 30 (46 MB -> 8 MB; originals are in git history).
- **Images.** Tour cards use the real `sizes` (2/3/6 column grid) and TripAdvisor photos
  get a 480w/720w `srcset` (`components/photo-plate.tsx`). TripAdvisor must stay a plain
  `<img>` (next/image gets 403 from their CDN); `...-480x320` exists, `360x240` does not.
- **Fonts.** latin-ext is a separate, non-preloaded Inter instance (85 KB no longer
  preloaded on `/ru` and `/en`).
- **JS.** sonner and lenis load after hydration (`components/ui/lazy-toaster.tsx`,
  `components/site/smooth-scroll.tsx`).
- **CLS.** `app/[locale]/loading.tsx` is `100svh` tall so the footer is off-screen while
  the page streams (it was a 0.32 layout shift).
- **A11y.** `--ink-muted` / `--ink-muted-soft` pass AA on canvas, surface-soft and
  surface-strong in both themes; footer and sitemap section titles are `h2`.

Traps hit on the way (do not repeat):

- `next/dynamic(..., { ssr: false })` in a layout adds `BAILOUT_TO_CLIENT_SIDE_RENDERING`
  and makes the LCP measurement flip between runs. Use an effect + `import()` instead.
- `experimental.inlineCss` put the CSS in the HTML three times (RSC copy) and made FCP
  worse (1.8 s vs 1.2 s). Dropped.
- Lighthouse scores are noisy (68-94 on identical code). Use the median of 3-5 runs, and
  confirm on staging/prod: the local Docker stack scored ~82 mobile where prod scores ~65.
- CookieYes is registered for farhaven.cloud, so on localhost it throws and Best
  Practices reads 96. That is a localhost artifact, not a regression.

Not done, on purpose: bfcache (pages are dynamic because `lib/catalog.ts` reads the
`currency` cookie, hence `no-store`); `motion` (~116 KB) and `@base-ui` (~200 KB) in the
first-load JS (`components/magicui/dock.tsx` is vendored, do not edit it); the About page
still loads a Pixabay video.

## Open: mobile LCP is bimodal on prod

Good runs: observed LCP ~290 ms, simulated 3.4 s, score 86. Bad runs: observed LCP
~1.5 s and simulated ~9 s (Lantern then counts ~3.8 MB of requests), score ~65. Server
response is stable (TTFB 130-200 ms), so it is a client-side LCP-candidate question
(suspects: hero poster / first video frame becoming the LCP element after other requests
finish). Not root-caused. Use `--save-assets` traces and look at
`largestContentfulPaint::Candidate` vs `...::Invalidate` events per run.

## Next: tour-page latency (the user's complaint: "opening a destination loads for a long time")

### Measurements (prod, 2026-09-25)

`/ru/destinations` is fine (TTFB 0.15 s, total 0.2-0.25 s). The slow one is the tour page
on a **cold** cache:

| City (tour page, first open) | Total | Second open |
|---|---|---|
| Queenstown | 4.5 s | 0.17 s |
| Dubai | 4.6 s | 0.16 s |
| Reykjavik | 1.8 s | 0.17 s |

`GET /api/v1/cities/<city>/hotels` cold: Amsterdam 4.5 s, Berlin 4.6 s, Athens 2.5 s,
Bangkok 2.1 s, Barcelona 0.75 s, Cairo 0.75 s; warm ~0.08 s. `.../summary` (Wikipedia)
is 0.1-0.2 s cold, so it is not the problem.

### Root cause

1. `frontend/app/[locale]/tours/[slug]/page.tsx` (~lines 52-63) awaits `getTours()` /
   `getTourDetail()` and then, sequentially, `getCitySummary()` + `getCityHotels()`.
   Nothing renders until all of them return, so the visitor sees only the
   `loading.tsx` bar for the full duration.
2. `backend/internal/httpapi/hotels.go` `fetchHotels` queries Geoapify, then scrapes
   `og:image` from every hotel's own website (one goroutine each, `ogImageTimeout = 4s`)
   and `wg.Wait()`s (~line 178) for the slowest. That wait is the 2-4.5 s.
   `handleCityHotels` also resolves the city through `s.viator.ResolveDestination` first;
   check how slow that is when cold.
3. The cache is `backend/internal/cache/cache.go` `TTLCache`: in-process, TTL 6 h for
   hotels (`geoapifyHotelsTTL`), no stale-while-revalidate, no single-flight, and it is
   **lost on every deploy/restart**. So after each release the first visitor of each of
   the ~24 cities pays the full cost. The Next data cache
   (`getCityHotels`, `revalidate: 3600` in `frontend/lib/catalog.ts`) is also lost on
   deploy, and it does not help the very first request.

### Plan (in this order)

1. **Stream, don't block (frontend, low risk, biggest win).** Render the tour immediately.
   Move the "About the city" block (`citySummary`, ~lines 302-337) and the hotels block
   (`cityHotels`, ~lines 339-360) into small async server components, each inside
   `<Suspense fallback={<skeleton/>}>`, and start their fetches without awaiting them in
   the page body. Give the skeletons the final height so there is no layout shift (the
   sections are below the fold). Target: content in ~0.2 s regardless of cache state.
2. **Don't wait for photo scraping in the request path (backend).** Return hotels
   straight away (name, address, link) and fetch `og:image` in the background, writing
   the enriched result back into the cache. Alternative if simpler: cap the whole photo
   phase at ~1 s and return whatever arrived. Trade-off: on a cold cache some hotels
   show no photo until the cache fills. Not yet confirmed with the user; `HotelCard`
   (`frontend/components/tours/hotel-card.tsx`) needs a photo-less state if it lacks one.
3. **Warm the cache (backend).** On API start and then every ~5 h (below the 6 h TTL),
   refresh hotels for every distinct tour city in a throttled background goroutine
   (~24 Geoapify calls per cycle; well inside the free quota). Add stale-while-revalidate
   to `TTLCache` (serve the stale entry, refresh in the background) so an expiry never
   blocks a visitor, and single-flight so concurrent misses share one load. Persisting
   the cache in Postgres is optional and only worth it if warm-up on start is not enough.

Second wave (smaller):

- The tour page fetches the whole catalogue (~170 tours) just to pick 3 "related". Add an
  API param (e.g. `related=<slug>&limit=3`) or filter server-side.
- `/ru/destinations` with no filter is ~190 KB gzip of HTML because `ToursGrid` receives
  every tour as a prop. Send the first ~24 and load the rest via the API.

### How to verify

```bash
# cold vs warm on prod/staging (pick a city that has not been opened yet)
curl -s -o /dev/null -w "ttfb=%{time_starttransfer}s total=%{time_total}s\n" \
  "https://staging.farhaven.cloud/ru/tours/<slug>"
curl -s -o /dev/null -w "%{time_total}s\n" \
  "https://staging.farhaven.cloud/api/v1/cities/<City>/hotels"
```

Acceptance: first open of any tour page renders content in <= ~0.5 s with the API cache
empty (restart the api container to empty it), and hotels appear afterwards without
shifting the layout. Re-run Lighthouse on a tour page afterwards (LCP, CLS).

## How to resume on another machine

```bash
git checkout dev && git pull
docker compose up -d --build                     # full prod-shaped stack: web :3000, nginx :8000
docker compose up -d --build web                 # after frontend changes
docker compose up -d --build api                 # after backend changes
docker compose exec api /app/api --seed-only     # idempotent re-seed if needed
```

Flow (see `docs/deploy.md`): commit to `dev` -> CI -> staging redeploys; check on
https://staging.farhaven.cloud; fast-forward `dev` into `main` -> prod redeploys.
Hotels need `GEOAPIFY_API_KEY` in a root `.env` locally, otherwise `/cities/:city/hotels`
answers 503 and the hotels block is simply absent.
