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

// Viator's photo CDN (CloudFront in front of TripAdvisor's media store) 403s
// a request with no browser signature - confirmed live: next/image's own
// server-side fetch (no User-Agent, no Referer) gets blocked for a good
// chunk of a card grid's images, while a real browser tab loading the same
// URL directly always succeeds (it has both). So these skip next/image
// entirely and load straight from the client, same as TourGallery/
// HotelCard already do for the same reason.
const NEEDS_PLAIN_IMG = new Set(["hare-media-cdn.tripadvisor.com"]);

function needsPlainImg(src: string): boolean {
  try {
    return NEEDS_PLAIN_IMG.has(new URL(src).hostname);
  } catch {
    return false;
  }
}

// The same CDN also serves each photo at 480x320 next to the 720x480 the API
// stores (checked live; 360x240 and below 403). Offering both lets a phone pull
// the small one for a ~200px card instead of the full original.
const TA_FULL = "attractions-splice-spp-720x480";
const TA_SMALL = "attractions-splice-spp-480x320";

function tripAdvisorSrcSet(src: string): string | undefined {
  return src.includes(TA_FULL)
    ? `${src.replace(TA_FULL, TA_SMALL)} 480w, ${src} 720w`
    : undefined;
}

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
  const [failed, setFailed] = useState(false);
  const onLoad = () => setLoaded(true);
  const onError = () => setFailed(true);
  const checkAlreadyComplete = (img: HTMLImageElement | null) => {
    // A cached image can finish loading before onLoad ever runs, so "load"
    // never fires - check .complete on mount too.
    if (img?.complete) setLoaded(true);
  };

  return (
    <div
      className={cn(
        "group/photo relative overflow-hidden rounded-lg bg-surface-strong",
        className,
      )}
      style={{ aspectRatio: ratio }}
    >
      {src && !failed ? (
        <>
          {needsPlainImg(src) ? (
            <img
              src={src}
              srcSet={tripAdvisorSrcSet(src)}
              sizes={sizes}
              alt={alt}
              loading={priority ? "eager" : "lazy"}
              decoding="async"
              onLoad={onLoad}
              onError={onError}
              ref={checkAlreadyComplete}
              className="absolute inset-0 size-full object-cover transition-transform duration-500 ease-out group-hover/photo:scale-105"
            />
          ) : (
            <Image
              src={src}
              alt={alt}
              fill
              sizes={sizes}
              priority={priority}
              onLoad={onLoad}
              onError={onError}
              ref={checkAlreadyComplete}
              className="object-cover transition-transform duration-500 ease-out group-hover/photo:scale-105"
            />
          )}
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
