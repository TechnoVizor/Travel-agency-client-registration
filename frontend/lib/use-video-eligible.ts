"use client";

import { useEffect, useState } from "react";

/**
 * Whether an autoplaying background video should actually be shown, vs.
 * falling back to a static poster: wide-enough viewport, no
 * prefers-reduced-motion, and no Save-Data. Used by any full-bleed video
 * banner (home hero, about page) to keep multi-MB clips off mobile/throttled
 * connections - see hero.tsx for the history (an unconditional autoplaying
 * video pool was the single biggest line item behind a 62 mobile Lighthouse
 * Performance score).
 *
 * Starts `false` so server and first client render agree (no flash of
 * video) - the real value lands a tick after mount, once matchMedia can run.
 */
export function useVideoEligible(minWidthPx = 768) {
  const [eligible, setEligible] = useState(false);

  useEffect(() => {
    const wide = window.matchMedia(`(min-width: ${minWidthPx}px)`);
    const reduced = window.matchMedia("(prefers-reduced-motion: reduce)");
    const saveData =
      "connection" in navigator &&
      Boolean((navigator as { connection?: { saveData?: boolean } }).connection?.saveData);

    const update = () => setEligible(wide.matches && !reduced.matches && !saveData);
    update();

    wide.addEventListener("change", update);
    reduced.addEventListener("change", update);
    return () => {
      wide.removeEventListener("change", update);
      reduced.removeEventListener("change", update);
    };
  }, [minWidthPx]);

  return eligible;
}
