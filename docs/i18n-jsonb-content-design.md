# i18n + JSONB content store — design

Status: **draft, awaiting review**. No code until this is signed off. This
is a schema change on a shared DB — loop in the second dev before P1.

Date: 2026-09-06

## Goal

1. Every piece of user-facing text lives in one structured place (Postgres
   JSONB), editable in the admin, so it can be indexed and translated.
2. Locale-prefixed routing ready for more languages later. English stays at
   the bare path; other locales get a prefix (`/es/...`).

## Locked decisions (from Q&A)

| Question | Answer |
|---|---|
| Where does text live? | **Full DB JSONB for everything** — catalog models + marketing/UI copy, admin-editable |
| Locale URL format | **As-needed prefix** — `/` is English, `/es/...` later. No `/en`. |
| i18n tooling | My call → **`next-intl`** (App Router standard, RSC-native, middleware routing, `generateMetadata` + hreflang support, one dependency) |

## Data model — backend (Go / GORM / Postgres)

### Translatable catalog models

`Tour`, `Experience`, `JournalPost` keep non-textual columns as-is
(`slug`, `priceCents`, `rating`, `photoUrl`, `durationDays`, `featured`,
coords, `isNew`). Their **string** fields move into one JSONB column:

```go
// datatypes.JSON from gorm.io/datatypes
Translations datatypes.JSON `gorm:"type:jsonb;not null;default:'{}'" json:"-"`
```

Shape: `{ "<locale>": { "<field>": "<value>", ... } }`

```json
{
  "en": { "title": "Kyoto temple trail", "country": "Japan", "groupType": "Private guide" },
  "es": { "title": "Ruta de templos de Kioto", "country": "Japón", "groupType": "Guía privado" }
}
```

Fields moved:
- Tour: `title`, `country`, `groupType`
- Experience: `title`, `location`, `priceLabel`
- JournalPost: `title`, `excerpt`; `publishedOn` becomes a real `date`
  column, formatted per-locale on the frontend

### Tour supplementary content

`frontend/lib/tour-content.ts` (summary, highlights, inclusions,
itinerary, meeting point, FAQ, gallery, coords, reviews) also moves to the
DB:

- `coords` → two `float8` columns on `Tour`
- `gallery` → `Tour.gallery datatypes.JSON` (`["/tours/kyoto-1.jpg", ...]`, not localised)
- summary / highlights / included / excluded / itinerary / meetingPoint /
  whatToBring / faqs → nested under `Tour.Translations["<locale>"]` as
  structured JSON (arrays / objects), not just flat strings
- `reviews` → new `Review` table (`tourId`, `authorName`, `country`,
  `rating`, `date`, `text` — `text` localisable but seed data stays `en`);
  ratings/counts computed from rows, replacing `reviewStats` fabrication

### Marketing / UI copy

New model:

```go
type ContentBlock struct {
    ID        uint           `gorm:"primaryKey" json:"id"`
    Namespace string         `gorm:"size:60;uniqueIndex:idx_cb_ns_key;not null" json:"namespace"`
    Key       string         `gorm:"size:120;uniqueIndex:idx_cb_ns_key;not null" json:"key"`
    Value     datatypes.JSON `gorm:"type:jsonb;not null" json:"value"` // { "<locale>": <string | array | object> }
    UpdatedAt time.Time      `json:"updatedAt"`
}
```

Namespaces mirror the frontend: `nav`, `home`, `search`, `tour`,
`journal`, `destinations`, `footer`, `forms`, `legal.privacy`,
`legal.terms`, `about`, `help`, `contact`, `trust`, `cancellations`,
`accessibility`, `notFound`, `seo`.

`Value` holds whatever shape the UI needs — a string, a list (FAQ items,
about stats, footer columns), an object. `next-intl` consumes it as its
message tree.

### Migration

Project has no production data (started Sep 2026), so **clean cut**, no
dual-write window:

1. `AutoMigrate` adds the new columns / `content_blocks` / `reviews`.
2. `seed.go` rewritten to populate `translations` (`en` only), `gallery`,
   coords, `content_blocks`, `reviews`.
3. One migration drops the now-dead string columns (`tours.title`,
   `tours.country`, `tours.group_type`, etc.) **after** P1+P2 land — keep
   them one release so a half-deployed state still renders (P6).
4. `docker compose down -v` + reseed in dev. Colleague does the same.

Add `gorm.io/datatypes` to `go.mod`.

## API

- Every catalog endpoint takes `?locale=<code>` (default `en`). Resolution:
  explicit param → `Accept-Language` → `en`. Unknown locale → `en`.
- Handlers **flatten** the requested locale onto the response so the
  frontend JSON shape is unchanged (`{ id, slug, title, country, ... }`).
  Missing locale key falls back to `en` per-field.
- New `GET /messages/:locale` → the full `ContentBlock` tree for that
  locale (flattened, `en` fallback), shaped as a `next-intl` message
  catalog. Cache-friendly (`Cache-Control`, ETag).
- New `GET /i18n/locales` → `["en"]` for now; drives the language switcher
  and `generateStaticParams`.
- Reviews: `GET /tours/:slug/reviews`.

## Frontend (`next-intl`)

### Routing

- `frontend/i18n/routing.ts` — `defineRouting({ locales: ['en'],
  defaultLocale: 'en', localePrefix: 'as-needed' })`
- `frontend/middleware.ts` — `next-intl` middleware + matcher excluding
  `/api`, `_next`, static, files
- `frontend/i18n/request.ts` — `getRequestConfig` loading messages from
  `GET /messages/:locale` (`next: { revalidate: 3600 }`), with a
  build-time `messages/en.json` snapshot as offline fallback (exported
  from the DB in CI; keeps SSR alive if the API is down, same rationale as
  today's `safe()` seed fallback)
- Move **all** of `app/*` routes under `app/[locale]/`. `app/layout.tsx`
  stays as the html shell; `app/[locale]/layout.tsx` adds
  `NextIntlClientProvider` + `setRequestLocale`
- Swap `next/link` / `usePathname` / `useRouter` for the wrappers from
  `i18n/routing` (`createNavigation`) everywhere

### Strings

Every literal → `useTranslations('ns')` (client) / `getTranslations`
(server) key. Done namespace by namespace, one commit each, so review
stays legible. Rough order: `nav` + `footer` → `home` → `search` →
`tour` → `destinations` → `journal` → `forms` → legal/misc pages → `seo`.

### Data layer

- `lib/api.ts` / `lib/catalog.ts`: thread `locale` through every fetch
  (from `getLocale()` server-side)
- `lib/tour-content.ts`: deleted — its data now comes from the localized
  Tour payload + `/tours/:slug/reviews`
- `lib/seed-data.ts`: marketing arrays deleted; the `en.json` snapshot is
  the offline fallback instead

### SEO (folds in idea 2)

- `generateMetadata` on every route: localized `title` / `description`
  (from `seo` namespace or tour content), `metadataBase`,
  `alternates.canonical`, `alternates.languages` (hreflang, `x-default` →
  `en`), OpenGraph (`gallery[0]` for tours), Twitter card
- JSON-LD: `Organization` + `WebSite` sitewide; `TouristTrip` +
  `AggregateRating` + `Review` on tour pages; `Article` on journal posts —
  all per-locale
- `app/sitemap.ts` — one entry per route per locale with `alternates`
- `app/robots.ts`

## Admin (GoAdmin)

- `content_blocks` CRUD: list by namespace/key, edit `value` as a JSON
  textarea (v1). Per-locale tabbed editor is a later nicety.
- Translatable models: add a JSON textarea for `translations` on the
  existing Tour / Experience / JournalPost forms.
- `reviews` CRUD.

## Ideas 1 / 4 / 5 folded in

- **1 — destination filters**: `/[locale]/destinations` reads
  `?category=&where=` from `searchParams`, filters, shows active filters as
  clearable chips + surfaces `dates`/`guests` from search read-only. Built
  after routing lands so it's locale-aware from day one.
- **4 — profile / wishlist / trip-history restyle**: done in P5, after
  strings are keyed, so it's translated from the start. B&W editorial
  system + real empty states.
- **5 — micropolish**: skeleton loaders for card images, `next/image`
  where the docker optimizer cooperates, `focus-visible` audit of the
  search panel / calendar / dock — applied per page as P2/P4/P5 touch it.

## Rollout phases (each shippable, committed)

| Phase | Scope | Breaks anything? |
|---|---|---|
| **P0** | This doc reviewed; second dev warned about the schema change | no |
| **P1** | Backend: `translations` + `gallery` + coords + `ContentBlock` + `Review`; migration; `seed.go` rewrite; `?locale` on handlers (en fallback); `/messages/:locale`, `/i18n/locales`, `/tours/:slug/reviews`. Old string columns kept. | no — old frontend still reads flattened `en` |
| **P2** | Frontend: `next-intl` scaffold, `app/[locale]/`, middleware, message loading + `en.json` snapshot, nav wrappers, `lib/*` locale threading, delete `tour-content.ts`. Then strings → keys, namespace per commit. | URLs unchanged (as-needed), site still en |
| **P3** | `generateMetadata` + hreflang + JSON-LD + `sitemap.ts` + `robots.ts` | no |
| **P4** | Idea 1 — destination filters, locale-aware | no |
| **P5** | Idea 4 — profile/wishlist/trip-history restyle + idea 5 micropolish | no |
| **P6** | Drop dead string columns from Go models; migration | needs P1+P2 shipped |
| **P7** (future) | Add `es`: translate `ContentBlock` rows + Tour `translations["es"]`, add `'es'` to `locales`. No code. | no |

## Risks / notes

- **API-down = broken static pages** once copy is in the DB. Mitigation:
  the build-time `messages/en.json` snapshot (CI exports it from the DB;
  `i18n/request.ts` uses it when the fetch fails). Catalog pages keep a
  small bundled `en` seed for the same reason, or accept a skeleton.
- **Perf**: `/messages/:locale` fetched per request — cache hard
  (`revalidate: 3600`, ETag, maybe build-time inline for `en`).
- **GoAdmin JSON textareas** are a rough editing UX; acceptable for v1.
- **Long diff**: mitigated by the namespace-per-commit approach in P2 and
  the phase split; nothing is user-visible until a real second locale
  ships (as-needed prefix keeps every current URL identical).
- **`generateStaticParams`** over `locales` for the `[locale]` segment.

## Open questions for review

1. Reviews: real `Review` table now, or keep the fabricated `reviewStats`
   and only move review *text* later? (Doc assumes real table.)
2. `messages/en.json` snapshot — commit it, or generate in CI only?
3. Journal `publishedOn` → real `date` column now, or leave the display
   string? (Doc assumes real date.)
4. Any locale beyond `en`/`es` on the roadmap that changes namespace or
   key design?
