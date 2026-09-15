"use client";

import Image from "next/image";
import { useVideoEligible } from "@/lib/use-video-eligible";
import { cn } from "@/lib/utils";

/**
 * A single full-bleed autoplaying video with a gradient + text overlay,
 * same treatment as the home hero (hero.tsx): a static poster below md
 * (and under prefers-reduced-motion/Save-Data) instead of the video, and a
 * taller aspect ratio on narrow screens so the overlaid text has room
 * (16/7 is a wide, short band that's under 200px tall at phone width - too
 * short for a heading + multiple paragraphs, which then got hidden behind
 * whatever sits below the banner). Single clip, not a carousel - about/page.tsx
 * is the only other user right now; pull the carousel bits back out of
 * hero.tsx here too if a second one shows up.
 */
export function VideoBanner({
  videoSrc,
  posterSrc,
  className,
  children,
}: {
  videoSrc: string;
  posterSrc: string;
  className?: string;
  children: React.ReactNode;
}) {
  const isVideo = useVideoEligible();

  return (
    <div
      className={cn(
        "relative aspect-[4/5] overflow-hidden rounded-xl bg-surface-strong sm:aspect-[16/9] md:aspect-[16/7]",
        className,
      )}
    >
      <Image
        src={posterSrc}
        alt=""
        fill
        priority
        sizes="100vw"
        className="object-cover"
      />

      {isVideo && (
        <video
          className="absolute inset-0 size-full object-cover"
          src={videoSrc}
          autoPlay
          muted
          loop
          playsInline
          preload="auto"
          aria-hidden="true"
        />
      )}

      {children}
    </div>
  );
}
