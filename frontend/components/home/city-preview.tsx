"use client";

import { useState, type ReactElement } from "react";
import { Tooltip as T } from "@base-ui/react/tooltip";
import { ExternalLink } from "lucide-react";
import { API_URL } from "@/lib/api";
import { cn } from "@/lib/utils";

type CitySummary = {
  title: string;
  description?: string;
  extract: string;
  thumbnailUrl?: string;
  wikipediaUrl?: string;
};

// Module-level so the fetch only happens once per city per page load, no
// matter how many times a visitor hovers it - the backend already caches
// the Wikipedia call itself, this just skips the round trip entirely.
const cache = new Map<string, Promise<CitySummary | null>>();

function loadSummary(city: string): Promise<CitySummary | null> {
  let pending = cache.get(city);
  if (!pending) {
    pending = fetch(`${API_URL}/api/v1/cities/${encodeURIComponent(city)}/summary`)
      .then((r) => (r.ok ? (r.json() as Promise<CitySummary>) : null))
      .catch(() => null);
    cache.set(city, pending);
  }
  return pending;
}

/**
 * Wraps a destination link with a hover/focus preview card pulling a short
 * Wikipedia summary for the city. Built on the same @base-ui/react/tooltip
 * primitives as components/ui/tooltip.tsx (shared Provider, same open
 * delay), just with a richer popup instead of the small dark label.
 */
export function CityPreview({
  city,
  children,
}: {
  city: string;
  children: ReactElement;
}) {
  const [summary, setSummary] = useState<CitySummary | null | undefined>(undefined);

  return (
    <T.Root
      onOpenChange={(open) => {
        if (open && summary === undefined) loadSummary(city).then(setSummary);
      }}
    >
      <T.Trigger render={children} />
      <T.Portal>
        <T.Positioner side="top" sideOffset={12} className="z-50">
          <T.Popup
            style={{ transformOrigin: "var(--transform-origin)" }}
            className={cn(
              "w-72 overflow-hidden rounded-2xl border border-hairline bg-popover text-left shadow-float outline-none",
              "transition-[transform,opacity] duration-150 ease-out",
              "data-[starting-style]:scale-95 data-[starting-style]:opacity-0",
              "data-[ending-style]:scale-95 data-[ending-style]:opacity-0",
              summary === null && "hidden",
            )}
          >
            {summary === undefined ? (
              <div className="p-4 text-sm text-ink-muted">Loading…</div>
            ) : summary ? (
              <>
                {summary.thumbnailUrl && (
                  // eslint-disable-next-line @next/next/no-img-element
                  <img
                    src={summary.thumbnailUrl}
                    // Same as city-sections.tsx: a credential-less CORS fetch
                    // makes the browser drop Wikimedia's cookies.
                    crossOrigin="anonymous"
                    alt=""
                    className="h-32 w-full object-cover"
                  />
                )}
                <div className="p-4">
                  <p className="text-sm font-semibold text-ink">{summary.title}</p>
                  <p className="mt-1 line-clamp-4 text-xs text-ink-muted">
                    {summary.extract}
                  </p>
                  {summary.wikipediaUrl && (
                    <a
                      href={summary.wikipediaUrl}
                      target="_blank"
                      rel="noreferrer"
                      className="mt-2 inline-flex items-center gap-1 text-xs font-medium text-ink underline underline-offset-4"
                    >
                      Wikipedia
                      <ExternalLink className="size-3" />
                    </a>
                  )}
                </div>
              </>
            ) : null}
          </T.Popup>
        </T.Positioner>
      </T.Portal>
    </T.Root>
  );
}
