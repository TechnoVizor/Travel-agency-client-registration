import { preconnect } from "react-dom";
import { cn } from "@/lib/utils";
import { tripAdvisorSrcSet } from "@/lib/photo";

/**
 * Header for the tour detail page. Given the place's photos it lays out a
 * bento grid (one lead image plus up to four supporting shots); with only
 * a single photo it falls back to one clean full-width image. The title
 * sits below the images, editorial-style, rather than over a zoomed crop.
 *
 * Plain <img> on purpose: next/image's optimizer is unreliable against the
 * dockerised dev server.
 */
function DurationBadge({ label }: { label: string }) {
  return (
    <span className="absolute left-3 top-3 rounded-full bg-popover px-2.5 py-1 text-[11px] font-semibold text-ink shadow-float">
      {label}
    </span>
  );
}

export function TourGallery({
  photos,
  title,
  kicker,
  alt,
  durationLabel,
}: {
  photos: string[];
  title: string;
  kicker: string;
  alt: string;
  durationLabel: string;
}) {
  const shots = photos.slice(0, 5);
  const bento = shots.length >= 3;

  // The lead photo is the page's LCP element and lives on a third-party CDN:
  // open that connection during the HTML parse instead of at the <img>.
  try {
    preconnect(new URL(shots[0]).origin);
  } catch {
    // relative or missing URL: same origin, nothing to warm up
  }

  return (
    <header className="mx-auto max-w-[1100px] px-5 pt-6 md:px-10">
      {bento ? (
        <div className="grid grid-cols-2 gap-2 sm:h-[clamp(420px,52vh,540px)] sm:grid-cols-4 sm:grid-rows-2">
          {shots.map((src, i) => (
            <div
              key={src}
              className={cn(
                "relative",
                i === 0
                  ? "col-span-2 sm:col-span-2 sm:row-span-2"
                  : undefined,
              )}
            >
              <img
                src={src}
                // Lead keeps the full 720w; the four small tiles take the 480w.
                srcSet={i === 0 ? undefined : tripAdvisorSrcSet(src)}
                sizes={i === 0 ? undefined : "(max-width: 639px) 50vw, 260px"}
                alt={i === 0 ? alt : ""}
                loading={i === 0 ? "eager" : "lazy"}
                fetchPriority={i === 0 ? "high" : undefined}
                decoding="async"
                className={cn(
                  "w-full rounded-lg object-cover",
                  i === 0
                    ? "aspect-video sm:aspect-auto sm:h-full"
                    : "aspect-square sm:aspect-auto sm:h-full",
                )}
              />
              {i === 0 && <DurationBadge label={durationLabel} />}
            </div>
          ))}
        </div>
      ) : (
        <div className="relative">
          <img
            src={shots[0]}
            alt={alt}
            loading="eager"
            fetchPriority="high"
            decoding="async"
            className="w-full rounded-lg object-cover"
            style={{ height: "clamp(360px, 50vh, 520px)" }}
          />
          <DurationBadge label={durationLabel} />
        </div>
      )}

      <p className="mt-6 font-mono text-xs uppercase tracking-wider text-ink-muted">
        {kicker}
      </p>
      <h1 className="mt-2 tracking-display text-3xl font-bold text-ink md:text-5xl">
        {title}
      </h1>
    </header>
  );
}
