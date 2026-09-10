"use client";

import { useEffect } from "react";
import Lenis from "lenis";
import { registerLenis } from "@/lib/lenis";

// Lenis drives the real `window.scrollY` (not a transformed wrapper), so
// `position: sticky`, the footer wordmark's scroll-driven dissolve, and the
// header's scroll listeners all keep working for free.
//
// `lerp` mode (frame-rate-independent smoothing) rather than `duration`
// mode: with `duration` every wheel tick kicks off a fixed ~1.4s eased
// animation, which stacks on fast scrolls and reads as laggy/detached.
// `lerp: 0.1` (Lenis's default, its recommendation for wheel) tracks the
// wheel continuously and settles quickly.
//
// Skipped entirely under `prefers-reduced-motion` — the whole point of
// that setting is "don't hijack my scroll", and native scroll is also the
// lighter path on a struggling machine.
export function SmoothScroll() {
  useEffect(() => {
    if (window.matchMedia("(prefers-reduced-motion: reduce)").matches) return;

    const lenis = new Lenis({
      lerp: 0.1,
    });

    registerLenis(lenis);

    let frame: number;
    function raf(time: number) {
      lenis.raf(time);
      frame = requestAnimationFrame(raf);
    }
    frame = requestAnimationFrame(raf);

    return () => {
      registerLenis(null);
      cancelAnimationFrame(frame);
      lenis.destroy();
    };
  }, []);

  return null;
}
