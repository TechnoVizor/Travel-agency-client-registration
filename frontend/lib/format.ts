// Pure display formatters. Kept out of catalog.ts so client components can
// import them without dragging in catalog.ts's server-only deps
// (next/headers, next-intl/server).

export function formatPrice(cents: number, currency = "USD"): string {
  return new Intl.NumberFormat("en-US", {
    style: "currency",
    currency,
    maximumFractionDigits: 0,
  }).format(cents / 100);
}

export function formatJournalDate(iso: string, locale = "en"): string {
  return new Date(iso).toLocaleDateString(locale, {
    month: "short",
    day: "numeric",
    year: "numeric",
    // publishedAt is UTC midnight; without this a viewer west of UTC sees the previous day.
    timeZone: "UTC",
  });
}
