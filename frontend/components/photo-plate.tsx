"use client";

import { useState } from "react";
import Image from "next/image";
import { cn } from "@/lib/utils";

type PhotoPlateProps = {
  src?: string;
  alt?: string;
  /** CSS aspect-ratio, e.g. "1 / 1", "4 / 3". */
  ratio?: string;
  sizes?: string;
  className?: string;
  priority?: boolean;
  children?: React.ReactNode;
};

/** Photo surface with the system's 14px corner clipping and a neutral fallback. */
export function PhotoPlate({
  src,
  alt = "",
  ratio = "1 / 1",
  sizes = "(max-width: 768px) 100vw, 400px",
  className,
  priority,
  children,
}: PhotoPlateProps) {
  const [loaded, setLoaded] = useState(false);
  return (
    <div
      className={cn(
        "group/photo relative overflow-hidden rounded-lg bg-surface-strong",
        className,
      )}
      style={{ aspectRatio: ratio }}
    >
      {src ? (
        <>
          <Image
            src={src}
            alt={alt}
            fill
            sizes={sizes}
            priority={priority}
            onLoad={() => setLoaded(true)}
            // A cached image can finish loading before this ref/effect ever
            // runs, so "load" never fires - check .complete on mount too.
            ref={(img) => {
              if (img?.complete) setLoaded(true);
            }}
            className="object-cover transition-transform duration-500 ease-out group-hover/photo:scale-105"
          />
          {/* Sits above the image, not the other way round, so the fade-out
              here never shares a transition-property list with the image's
              own hover-scale transform. */}
          <span
            aria-hidden
            className={cn(
              "pointer-events-none absolute inset-0 bg-surface-strong transition-opacity duration-300 ease-out",
              loaded ? "opacity-0" : "skeleton-shimmer opacity-100",
            )}
          />
        </>
      ) : (
        <span className="absolute inset-0 grid place-items-center text-[13px] text-ink-muted-soft">
          Photo
        </span>
      )}
      {children}
    </div>
  );
}
