"use client";

import { useEffect, useRef, useState, useSyncExternalStore } from "react";

type ParsedValue = { target: number; prefix: string; suffix: string };

const REDUCED_MOTION_QUERY = "(prefers-reduced-motion: reduce)";

function subscribeReducedMotion(onChange: () => void) {
  const mq = window.matchMedia(REDUCED_MOTION_QUERY);
  mq.addEventListener("change", onChange);
  return () => mq.removeEventListener("change", onChange);
}

function getReducedMotionSnapshot() {
  return window.matchMedia(REDUCED_MOTION_QUERY).matches;
}

// SSR (and the client's first hydration pass) has no matchMedia, so assume
// motion is fine - matches this component's pre-existing SSR output (starts
// at 0, animates in). useSyncExternalStore corrects it right after hydration
// if the real preference differs, with no setState-in-effect of our own.
function getServerReducedMotionSnapshot() {
  return false;
}

function usePrefersReducedMotion() {
  return useSyncExternalStore(subscribeReducedMotion, getReducedMotionSnapshot, getServerReducedMotionSnapshot);
}

function parseValue(value: string): ParsedValue | null {
  const match = value.match(/[\d,]+/);
  if (!match || match.index === undefined) return null;
  return {
    target: parseInt(match[0].replace(/,/g, ""), 10),
    prefix: value.slice(0, match.index),
    suffix: value.slice(match.index + match[0].length),
  };
}

function format(n: number, { prefix, suffix }: ParsedValue) {
  return `${prefix}${n.toLocaleString("en-US")}${suffix}`;
}

/**
 * Counts up from 0 to the numeric portion of `value` once it scrolls into
 * view, keeping any surrounding formatting (e.g. the "+" in "12,000+")
 * intact. `tabular-nums` keeps the digits from jittering their width mid
 * count; motion is skipped entirely under prefers-reduced-motion. Falls
 * back to the raw string when there's nothing numeric to animate.
 */
export function CountUp({
  value,
  duration = 2000,
}: {
  value: string;
  duration?: number;
}) {
  const parsed = parseValue(value);
  const prefersReducedMotion = usePrefersReducedMotion();
  const ref = useRef<HTMLSpanElement>(null);
  const [display, setDisplay] = useState(() => (parsed ? format(0, parsed) : value));

  useEffect(() => {
    // Reduced motion shows the final value directly (see `shown` below) -
    // nothing to animate, so no setState here.
    if (!parsed || prefersReducedMotion) return;
    const el = ref.current;
    if (!el) return;

    let frame: number;
    const observer = new IntersectionObserver(
      ([entry]) => {
        if (!entry.isIntersecting) return;
        observer.disconnect();
        const start = performance.now();
        const step = (now: number) => {
          const progress = Math.min(Math.max((now - start) / duration, 0), 1);
          // easeOutCubic, fast out of the gate, gentle settle onto the target
          const eased = 1 - Math.pow(1 - progress, 3);
          setDisplay(format(Math.round(parsed.target * eased), parsed));
          if (progress < 1) frame = requestAnimationFrame(step);
        };
        frame = requestAnimationFrame(step);
      },
      { threshold: 0.4, rootMargin: "0px 0px -8% 0px" },
    );
    observer.observe(el);
    return () => {
      observer.disconnect();
      cancelAnimationFrame(frame);
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [value, prefersReducedMotion]);

  const shown = parsed && prefersReducedMotion ? format(parsed.target, parsed) : display;

  return (
    <span ref={ref} className="tabular-nums">
      {shown}
    </span>
  );
}
