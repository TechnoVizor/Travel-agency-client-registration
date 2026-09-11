"use client";

import { useEffect, useRef, useState } from "react";
import { TourCard } from "@/components/home/tour-card";
import type { Tour } from "@/lib/types";

const PAGE_SIZE = 12;

/**
 * Renders the (already fetched + filtered) tour list a page at a time,
 * revealing the next batch as a sentinel below the grid scrolls into view -
 * infinite scroll over data already on the client, not a paginated fetch.
 * Keeps a catalogue that grows into the hundreds/thousands from ever
 * mounting that many cards (and their images) at once, which is what
 * actually bogs a weak machine down, not the JSON payload itself.
 */
export function ToursGrid({ tours }: { tours: Tour[] }) {
  const [visibleCount, setVisibleCount] = useState(PAGE_SIZE);
  const sentinelRef = useRef<HTMLDivElement>(null);

  // New filter/sort results start over at one page, not wherever the
  // previous list's scroll position had gotten to. Adjusted directly during
  // render (React's own pattern for "reset state when a prop changes")
  // instead of an effect - it takes effect before this render's own paint
  // rather than one commit later, and doesn't set state from an effect body.
  const [prevTours, setPrevTours] = useState(tours);
  if (tours !== prevTours) {
    setPrevTours(tours);
    setVisibleCount(PAGE_SIZE);
  }

  useEffect(() => {
    const el = sentinelRef.current;
    if (!el || visibleCount >= tours.length) return;
    const observer = new IntersectionObserver(
      ([entry]) => {
        if (entry.isIntersecting) {
          setVisibleCount((c) => Math.min(c + PAGE_SIZE, tours.length));
        }
      },
      // Loads the next page before the sentinel is actually on screen, so
      // scrolling never outruns it and shows a gap.
      { rootMargin: "600px" },
    );
    observer.observe(el);
    return () => observer.disconnect();
  }, [visibleCount, tours.length]);

  const visible = tours.slice(0, visibleCount);

  return (
    <>
      <div className="mt-10 grid grid-cols-2 gap-x-4 gap-y-10 sm:grid-cols-3 lg:grid-cols-6">
        {visible.map((tour) => (
          <TourCard key={tour.id} tour={tour} />
        ))}
      </div>
      {visibleCount < tours.length && (
        <div ref={sentinelRef} aria-hidden className="h-px" />
      )}
    </>
  );
}
