"use client";

import { useEffect, useRef, useState } from "react";

type ParsedValue = { target: number; prefix: string; suffix: string };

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
 * intact throughout the animation. Falls back to rendering the raw string
 * for values with no digits to animate.
 */
export function CountUp({
  value,
  duration = 1500,
}: {
  value: string;
  duration?: number;
}) {
  const parsed = parseValue(value);
  const ref = useRef<HTMLSpanElement>(null);
  const [display, setDisplay] = useState(() => (parsed ? format(0, parsed) : value));

  useEffect(() => {
    if (!parsed) return;
    const el = ref.current;
    if (!el) return;

    let frame: number;
    const observer = new IntersectionObserver(
      ([entry]) => {
        if (!entry.isIntersecting) return;
        observer.disconnect();
        const start = performance.now();
        const step = (now: number) => {
          const progress = Math.min((now - start) / duration, 1);
          const eased = 1 - Math.pow(1 - progress, 3);
          setDisplay(format(Math.round(parsed.target * eased), parsed));
          if (progress < 1) frame = requestAnimationFrame(step);
        };
        frame = requestAnimationFrame(step);
      },
      { threshold: 0.4 },
    );
    observer.observe(el);
    return () => {
      observer.disconnect();
      cancelAnimationFrame(frame);
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [value]);

  return <span ref={ref}>{display}</span>;
}
