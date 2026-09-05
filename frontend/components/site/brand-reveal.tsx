"use client";

import { useEffect, useRef, useState } from "react";

// Fully hidden at rest — it stays tucked away behind the page and only
// solidifies into view once you scroll far enough to actively reveal it,
// rather than sitting faintly visible the whole time.
const HIDDEN_OPACITY = 0;
const SOLID_OPACITY = 1;

// Scroll distance (px) over which the fade completes. Tying this to the
// word's own rendered height (~150-250px) made the whole fade finish
// within a single wheel tick, which read as an instant on/off rather than
// a gradual reveal — a fixed, deliberately larger distance gives it room
// to actually be seen.
const TRANSITION_PX = 480;

function clamp(n: number, min: number, max: number) {
  return Math.min(max, Math.max(min, n));
}

/**
 * The giant "Farhaven" wordmark near the bottom of every page. It stays
 * completely hidden behind the page until scrolled into view — unlike
 * `Reveal`, this isn't a one-shot "fade in once and stay", it's driven
 * continuously by scroll position: invisible, then solidifying into view
 * as it rises from the bottom of the viewport, holding while fully in
 * view, then fading back to fully hidden as it clears the viewport again
 * (scrolling past it either direction). A single static wordmark, not an
 * infinite repeating marquee.
 */
export function BrandReveal() {
  const ref = useRef<HTMLDivElement>(null);
  const [opacity, setOpacity] = useState(HIDDEN_OPACITY);

  useEffect(() => {
    const el = ref.current;
    if (!el) return;

    let frame = 0;
    const update = () => {
      frame = 0;
      const rect = el.getBoundingClientRect();
      const vh = window.innerHeight;
      // Solidifies over TRANSITION_PX of scroll as the top edge rises from
      // the bottom of the viewport, then fades back to fully hidden over
      // TRANSITION_PX as the bottom edge clears the top.
      const enter = clamp((vh - rect.top) / TRANSITION_PX, 0, 1);
      const exit = clamp(rect.bottom / TRANSITION_PX, 0, 1);
      const p = Math.min(enter, exit);
      setOpacity(HIDDEN_OPACITY + p * (SOLID_OPACITY - HIDDEN_OPACITY));
    };

    const onScroll = () => {
      if (frame) return;
      frame = requestAnimationFrame(update);
    };

    update();
    window.addEventListener("scroll", onScroll, { passive: true });
    window.addEventListener("resize", onScroll);
    return () => {
      window.removeEventListener("scroll", onScroll);
      window.removeEventListener("resize", onScroll);
      if (frame) cancelAnimationFrame(frame);
    };
  }, []);

  return (
    // pt-[24vh] is a deliberate dead zone: nothing here changes for that
    // stretch of scroll, so the footer above (copyright, links) reads as a
    // complete, finished page before any hint of the wordmark shows up —
    // matching primefold.ai, where the reveal only starts well after their
    // footer content already looks done, not immediately after it.
    <div className="overflow-hidden pt-[24vh] pb-10 md:pt-[28vh] md:pb-16">
      <div ref={ref} aria-hidden="true" className="select-none text-center" style={{ opacity }}>
        <span className="text-[clamp(3rem,14vw,11rem)] font-bold leading-none tracking-tight text-ink">
          Farhaven
        </span>
      </div>
    </div>
  );
}
