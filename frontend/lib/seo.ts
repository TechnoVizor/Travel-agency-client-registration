import type { Metadata } from "next";
import { getLocale } from "next-intl/server";
import { getPathname } from "@/lib/i18n/navigation";
import { routing } from "@/lib/i18n/routing";

// Absolute origin for canonical URLs, sitemap entries, and JSON-LD @id/url.
// Metadata itself resolves relative paths against metadataBase (set in the
// root layout); sitemap.ts and structured data need the string form.
export const SITE_URL = (
  process.env.NEXT_PUBLIC_SITE_URL ?? "http://localhost:3000"
).replace(/\/$/, "");

export const SITE_NAME = "Farhaven";

// One real travel photo already bundled, used as the default social card.
export const DEFAULT_OG_IMAGE = "/tours/bali-1.jpg";

type PageMetaInput = {
  title: string;
  description: string;
  /** Route path without a locale prefix, e.g. "/about" or "/tours/kyoto-temple-trail". */
  path: string;
  images?: string[];
  type?: "website" | "article";
  publishedTime?: string;
  /** Bypass the "%s · Farhaven" title template (home page). */
  absoluteTitle?: boolean;
  /** Auth walls and account pages: keep them out of the index. */
  noIndex?: boolean;
};

/** Trim copy to a meta-description-friendly length on a word boundary. */
export function clampDescription(text: string, max = 160): string {
  const flat = text.replace(/\s+/g, " ").trim();
  if (flat.length <= max) return flat;
  const cut = flat.slice(0, max - 1);
  return `${cut.slice(0, cut.lastIndexOf(" "))}…`;
}

/** Localised path for one locale, honouring the as-needed prefix. */
export function localePath(path: string, locale: string): string {
  return getPathname({ href: path, locale });
}

/** hreflang map: one entry per locale plus x-default (points at the default locale). */
function languageAlternates(path: string): Record<string, string> {
  const languages: Record<string, string> = {};
  for (const locale of routing.locales) {
    languages[locale] = localePath(path, locale);
  }
  languages["x-default"] = localePath(path, routing.defaultLocale);
  return languages;
}

export async function pageMeta({
  title,
  description,
  path,
  images = [DEFAULT_OG_IMAGE],
  type = "website",
  publishedTime,
  absoluteTitle = false,
  noIndex = false,
}: PageMetaInput): Promise<Metadata> {
  // Self-referencing canonical: /ru must not name the English page as its
  // canonical, or search engines drop it and the hreflang set stops being
  // reciprocal.
  const canonical = localePath(path, await getLocale());
  return {
    title: absoluteTitle ? { absolute: title } : title,
    description,
    alternates: { canonical, languages: languageAlternates(path) },
    robots: noIndex ? { index: false, follow: false } : undefined,
    openGraph: {
      title,
      description,
      url: canonical,
      siteName: SITE_NAME,
      type,
      images,
      ...(publishedTime ? { publishedTime } : {}),
    },
    twitter: { card: "summary_large_image", title, description, images },
  };
}
