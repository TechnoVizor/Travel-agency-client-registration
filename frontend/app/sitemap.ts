import type { MetadataRoute } from "next";
import { routing } from "@/lib/i18n/routing";
import { SITE_URL, localePath } from "@/lib/seo";
import { getTours, getJournal } from "@/lib/catalog";

// Public, indexable routes. Auth and account pages are left out (see robots.ts).
const STATIC_PATHS = [
  "/",
  "/destinations",
  "/journal",
  "/about",
  "/contact",
  "/help",
  "/cancellations",
  "/trust-safety",
  "/accessibility",
  "/privacy",
  "/terms",
  "/cookies",
  "/sitemap",
];

export default async function sitemap(): Promise<MetadataRoute.Sitemap> {
  const [tours, journal] = await Promise.all([getTours(), getJournal()]);
  const paths = [
    ...STATIC_PATHS,
    ...tours.map((t) => `/tours/${t.slug}`),
    ...journal.map((p) => `/journal/${p.slug}`),
  ];

  return paths.map((path) => ({
    url: `${SITE_URL}${localePath(path, routing.defaultLocale)}`,
    lastModified: new Date(),
    alternates: {
      languages: Object.fromEntries(
        routing.locales.map((l) => [l, `${SITE_URL}${localePath(path, l)}`]),
      ),
    },
  }));
}
