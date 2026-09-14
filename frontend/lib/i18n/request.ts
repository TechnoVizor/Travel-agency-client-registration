import { getRequestConfig } from "next-intl/server";
import { hasLocale } from "next-intl";
import { routing } from "./routing";
import fallbackMessages from "../../messages/en.json";
import { API_BASE } from "@/lib/api";

// Messages come from the API (`GET /messages/:locale`, backed by the
// ContentBlock table so the admin can edit copy without a redeploy).
// The committed messages/en.json is the offline fallback — used when the
// API is unreachable, matching the seed-data fallback used for the catalog.
export default getRequestConfig(async ({ requestLocale }) => {
  const requested = await requestLocale;
  const locale = hasLocale(routing.locales, requested)
    ? requested
    : routing.defaultLocale;

  let messages: Record<string, unknown> = fallbackMessages;
  try {
    // Short revalidate so admin copy edits propagate within a minute
    // (and dev iteration isn't stuck behind an hour-long cache).
    const res = await fetch(`${API_BASE}/api/v1/messages/${locale}`, {
      next: { revalidate: 60 },
    });
    if (res.ok) {
      const data = await res.json();
      if (data && typeof data === "object" && Object.keys(data).length > 0) {
        messages = { ...fallbackMessages, ...data };
      }
    }
  } catch {
    // keep the bundled snapshot
  }

  return { locale, messages };
});
