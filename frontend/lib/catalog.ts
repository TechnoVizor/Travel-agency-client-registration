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
  Review,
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

export const getTours = (sort?: string) =>
  safe<Tour[]>(
    sort ? `/tours?sort=${sort}` : "/tours",
    sort && FALLBACK_SORTERS[sort]
      ? [...FALLBACK_TOURS].sort(FALLBACK_SORTERS[sort])
      : FALLBACK_TOURS,
  );
export const getFeaturedTours = () =>
  safe<Tour[]>("/tours?featured=true", FALLBACK_TOURS.filter((t) => t.featured));
export const getExperiences = () =>
  safe<Experience[]>("/experiences", FALLBACK_EXPERIENCES);
export const getJournal = () =>
  safe<JournalPost[]>("/journal", FALLBACK_JOURNAL);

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
    return await api<Tour>(`/tours/${slug}`, { next: { revalidate: 60 } } as RequestInit);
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
    return await api<TourDetail>(`/tours/${slug}?locale=${locale}`, {
      next: { revalidate: 60 },
    } as RequestInit);
  } catch {
    return undefined;
  }
}

export async function getTourReviews(slug: string): Promise<Review[]> {
  try {
    // Not cached: a review posted from the tour page has to show up (and bump
    // the count/average) on the very next render, which router.refresh() drives.
    return await api<Review[]>(`/tours/${slug}/reviews`, {
      cache: "no-store",
    } as RequestInit);
  } catch {
    return [];
  }
}

export async function getJournalPost(slug: string): Promise<JournalPost | undefined> {
  const posts = await getJournal();
  return posts.find((p) => p.slug === slug) ?? FALLBACK_JOURNAL.find((p) => p.slug === slug);
}

export function formatPrice(cents: number): string {
  return `$${Math.round(cents / 100).toLocaleString("en-US")}`;
}

export function formatJournalDate(iso: string): string {
  return new Date(iso).toLocaleDateString("en-US", {
    month: "short",
    day: "numeric",
    year: "numeric",
  });
}
