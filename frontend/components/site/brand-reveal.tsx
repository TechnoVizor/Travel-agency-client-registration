"use client";

import { useEffect, useRef, useState } from "react";

// Distance (px) of scroll over which the dissolve plays. CSS scroll-driven
// animations (`animation-timeline: view()`) tie this to the element's own
// height by default — ~176px at this font size, under a screen's worth of
// scroll — which read as an instant snap rather than a visible dissolve.
// Driving it from scroll position directly gives control over that distance.
//
// The mark is the last thing on the page, so there's only ever ~its own
// height worth of scroll left after it starts appearing before the document
// runs out — a bigger value than that never reaches full opacity, it just
// caps partway through the fade forever. Kept safely under that budget; the
// max-scroll snap below is the actual guarantee.
const TRANSITION_PX = 170;

function clamp(n: number, min: number, max: number) {
  return Math.min(max, Math.max(min, n));
}

// The giant "Farhaven" wordmark at the bottom of the footer. Position comes
// from the same technique as primefold.ai's footer mark: it's normal
// document content, so it scrolls into view like anything else, then locks
// in place via `position: sticky` once it reaches the bottom of the footer
// — the footer's `overflow-clip` caps how far the sticky lock can travel,
// which is what stops it from sliding any further once pinned. The
// fade-in on top of that is scroll-driven separately below.
//
// `-z-10` keeps it behind the footer's nav content (which gets its own
// opaque background in site-footer.tsx): sticky elements paint above static
// ones regardless of DOM order, so without this the mark would render on
// top of the columns instead of sliding out from underneath them.
export function BrandReveal() {
  const ref = useRef<HTMLSpanElement>(null);
  const [progress, setProgress] = useState(0);

  useEffect(() => {
    const el = ref.current;
    if (!el) return;

    let frame = 0;
    const update = () => {
      frame = 0;
      const rect = el.getBoundingClientRect();
      const enter = clamp((window.innerHeight - rect.top) / TRANSITION_PX, 0, 1);
      // Once `position: sticky` locks the mark in place, its rect stops
      // moving — if that happens to land before `enter` reaches 1, it would
      // otherwise stay blurred forever. The page can't scroll any further
      // at that point, so force full clarity once we're at the bottom.
      const maxScroll = document.documentElement.scrollHeight - window.innerHeight;
      setProgress(window.scrollY >= maxScroll - 1 ? 1 : enter);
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
    <div className="sticky bottom-0 -z-10 overflow-clip pt-2 pb-6 md:pt-4 md:pb-10">
      <span
        ref={ref}
        aria-hidden="true"
        className="block select-none text-center text-[clamp(3rem,14vw,11rem)] font-bold leading-none tracking-tight text-neutral-800 transition-opacity duration-300 ease-out"
        style={{ opacity: progress }}
      >
        Farhaven
      </span>
    </div>
  );
}
