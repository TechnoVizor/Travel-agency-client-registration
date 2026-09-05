import { Fragment } from "react";
import { cn } from "@/lib/utils";

/**
 * Reveals a line of text word by word — each word fades up out of a light
 * blur, staggered by its position. Pure CSS: the `.words-reveal` keyframe
 * in globals.css runs once on mount, so there's no scroll-observer that
 * could leave a heading invisible. Renders as a plain inline run of
 * <span>s, so it drops into an <h1>/<h2> without changing layout.
 */
export function TextReveal({
  text,
  className,
  stagger = 55,
}: {
  text: string;
  className?: string;
  stagger?: number;
}) {
  const words = text.split(" ");
  return (
    <span className={cn("words-reveal", className)}>
      {words.map((word, i) => (
        <Fragment key={`${word}-${i}`}>
          <span style={{ animationDelay: `${i * stagger}ms` }}>{word}</span>
          {i < words.length - 1 ? " " : null}
        </Fragment>
      ))}
    </span>
  );
}
