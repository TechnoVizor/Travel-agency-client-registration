import { api } from "./api";
import {
  FALLBACK_EXPERIENCES,
  FALLBACK_JOURNAL,
  FALLBACK_TOURS,
} from "./seed-data";
import type { Experience, JournalPost, Tour } from "./types";

// Catalogue reads for Server Components. Revalidate hourly; fall back to the
// bundled seed data if the API is unreachable so pages always render.

async function safe<T>(path: string, fallback: T): Promise<T> {
  try {
    return await api<T>(path, { next: { revalidate: 3600 } } as RequestInit);
  } catch {
    return fallback;
  }
}

export const getTours = () => safe<Tour[]>("/tours", FALLBACK_TOURS);
export const getFeaturedTours = () =>
  safe<Tour[]>("/tours?featured=true", FALLBACK_TOURS.filter((t) => t.featured));
export const getExperiences = () =>
  safe<Experience[]>("/experiences", FALLBACK_EXPERIENCES);
export const getJournal = () =>
  safe<JournalPost[]>("/journal", FALLBACK_JOURNAL);

export function formatPrice(cents: number): string {
  return `$${Math.round(cents / 100).toLocaleString("en-US")}`;
}
