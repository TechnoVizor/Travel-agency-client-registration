import { cookies } from "next/headers";
import { getLocale } from "next-intl/server";
import { api } from "./api";
import {
  FALLBACK_EXPERIENCES,
  FALLBACK_JOURNAL,
  FALLBACK_TOURS,
} from "./seed-data";
import type {
  CityHotels,
  CitySummary,
  Experience,
  JournalPost,
  Tour,
  TourDetail,
} from "./types";

// Catalogue reads for Server Components. Revalidate every 60s; fall back to the
// bundled seed data if the API is unreachable so pages always render.

async function safe<T>(path: string, fallback: T): Promise<T> {
  try {
    return await api<T>(path, { next: { revalidate: 60 } } as RequestInit);
  } catch {
    return fallback;
  }
}

// Fallback sorters mirror the backend's ?sort values (httpapi/catalog.go's
// tourSortOrders) for the rare case the API is unreachable; "popular" has no
// client-side signal to sort by (no review count on Tour) so it falls back
// unsorted, same as the other catalogue fallbacks.
const FALLBACK_SORTERS: Record<string, (a: Tour, b: Tour) => number> = {
  price_asc: (a, b) => a.priceCents - b.priceCents,
  price_desc: (a, b) => b.priceCents - a.priceCents,
  rating: (a, b) => b.rating - a.rating,
};

// The currency switcher (#31) stores the chosen ISO code in a cookie so the
// server-rendered catalogue can ask the API to convert prices (#13). Absent
// or "USD" -> no param, API returns original USD.
async function currencyParam(): Promise<string> {
  const code = (await cookies()).get("currency")?.value;
  return code && code !== "USD" ? `currency=${encodeURIComponent(code)}` : "";
}

function withQuery(path: string, ...parts: string[]): string {
  const qs = parts.filter(Boolean).join("&");
  return qs ? `${path}?${qs}` : path;
}

export const getTours = async (sort?: string) =>
  safe<Tour[]>(
    withQuery(
      "/tours",
      sort ? `sort=${sort}` : "",
      `locale=${await getLocale()}`,
      await currencyParam(),
    ),
    sort && FALLBACK_SORTERS[sort]
      ? [...FALLBACK_TOURS].sort(FALLBACK_SORTERS[sort])
      : FALLBACK_TOURS,
  );
export const getFeaturedTours = async () =>
  safe<Tour[]>(
    withQuery("/tours", "featured=true", `locale=${await getLocale()}`, await currencyParam()),
    FALLBACK_TOURS.filter((t) => t.featured),
  );
export const getExperiences = async () =>
  safe<Experience[]>(withQuery("/experiences", `locale=${await getLocale()}`), FALLBACK_EXPERIENCES);
export const getJournal = async () =>
  safe<JournalPost[]>(withQuery("/journal", `locale=${await getLocale()}`), FALLBACK_JOURNAL);

/** Wikipedia blurb for a destination. Undefined when the city can't be
 * resolved or the API is unreachable - callers just hide the section. */
export async function getCitySummary(city: string): Promise<CitySummary | undefined> {
  try {
    return await api<CitySummary>(`/cities/${encodeURIComponent(city)}/summary`, {
      next: { revalidate: 60 * 60 },
    } as RequestInit);
  } catch {
    return undefined;
  }
}

/** Real hotels for a destination (StayAPI/Booking.com). Empty when the
 * integration isn't configured or the city can't be resolved. */
export async function getCityHotels(city: string): Promise<CityHotels> {
  try {
    return await api<CityHotels>(`/cities/${encodeURIComponent(city)}/hotels`, {
      next: { revalidate: 60 * 60 },
    } as RequestInit);
  } catch {
    return { hotels: [] };
  }
}

export async function getTour(slug: string): Promise<Tour | undefined> {
  try {
    return await api<Tour>(
      withQuery(`/tours/${slug}`, await currencyParam()),
      { next: { revalidate: 60 } } as RequestInit,
    );
  } catch {
    return FALLBACK_TOURS.find((t) => t.slug === slug);
  }
}

/** Full tour payload (long-form content merged in for the active locale). */
export async function getTourDetail(
  slug: string,
): Promise<TourDetail | undefined> {
  const locale = await getLocale();
  try {
    return await api<TourDetail>(
      withQuery(`/tours/${slug}`, `locale=${locale}`, await currencyParam()),
      { next: { revalidate: 60 } } as RequestInit,
    );
  } catch {
    return undefined;
  }
}

export async function getJournalPost(slug: string): Promise<JournalPost | undefined> {
  const posts = await getJournal();
  return posts.find((p) => p.slug === slug) ?? FALLBACK_JOURNAL.find((p) => p.slug === slug);
}

