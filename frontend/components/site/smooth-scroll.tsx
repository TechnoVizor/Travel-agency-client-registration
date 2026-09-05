"use client";

import { useEffect } from "react";
import Lenis from "lenis";
import { registerLenis } from "@/lib/lenis";

// Matches primefold.ai's own Lenis setup (duration 1.4, Lenis's default
// expo-out easing) for the same weighted, inertial scroll feel — the
// footer wordmark's scroll-driven dissolve rides on top of this for free,
// since Lenis drives the real `window.scrollY` rather than a transformed
// wrapper, so it doesn't fight `position: sticky` or existing scroll
// listeners.
export function SmoothScroll() {
  useEffect(() => {
    const lenis = new Lenis({
      duration: 1.4,
      easing: (t: number) => Math.min(1, 1.001 - Math.pow(2, -10 * t)),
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
