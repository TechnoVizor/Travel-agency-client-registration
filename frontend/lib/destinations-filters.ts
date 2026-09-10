// Shared shape + URL helpers for the /destinations query string. The page
// filters `where`/`category`/price/duration client-side after fetching all
// tours (only `sort` is an API param); every control that builds a
// destinations URL goes through `destinationsHref` so switching one filter
// never drops the others.

export type TourFilterParams = {
  where?: string;
  category?: string;
  sort?: string;
  priceMin?: string;
  priceMax?: string;
  daysMin?: string;
  daysMax?: string;
};

const FILTER_KEYS: (keyof TourFilterParams)[] = [
  "where",
  "category",
  "sort",
  "priceMin",
  "priceMax",
  "daysMin",
  "daysMax",
];

export function destinationsHref(params: TourFilterParams): string {
  const sp = new URLSearchParams();
  for (const key of FILTER_KEYS) {
    const value = params[key];
    if (value) sp.set(key, String(value));
  }
  const qs = sp.toString();
  return qs ? `/destinations?${qs}` : "/destinations";
}

/** Price slider works in whole dollars; snap to this granularity. */
export const PRICE_STEP = 50;

/** Widest [min, max] the price slider should span, in dollars, snapped
 *  outward to `PRICE_STEP` so the untouched slider includes every tour. */
export function priceBoundsOf(cents: number[]): [number, number] {
  if (cents.length === 0) return [0, 5000];
  const lo = Math.floor(Math.min(...cents) / 100 / PRICE_STEP) * PRICE_STEP;
  const hi = Math.ceil(Math.max(...cents) / 100 / PRICE_STEP) * PRICE_STEP;
  return lo === hi ? [lo, hi + PRICE_STEP] : [lo, hi];
}

export function dayBoundsOf(days: number[]): [number, number] {
  if (days.length === 0) return [1, 30];
  const lo = Math.min(...days);
  const hi = Math.max(...days);
  return lo === hi ? [lo, hi + 1] : [lo, hi];
}

/** Read a `min`/`max` param pair, clamped to `[lo, hi]`. Absent or invalid
 *  ends fall back to the bound, so a missing param is a no-op filter. */
export function clampRange(
  rawMin: string | undefined,
  rawMax: string | undefined,
  [lo, hi]: [number, number],
): [number, number] {
  const clamp = (raw: string | undefined, fallback: number) => {
    const n = Number(raw);
    return raw && Number.isFinite(n) ? Math.max(lo, Math.min(hi, Math.round(n))) : fallback;
  };
  const min = clamp(rawMin, lo);
  const max = clamp(rawMax, hi);
  return min <= max ? [min, max] : [lo, hi];
}
