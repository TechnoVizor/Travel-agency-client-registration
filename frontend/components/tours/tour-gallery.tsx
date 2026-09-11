import { cn } from "@/lib/utils";

/**
 * Header for the tour detail page. Given the place's photos it lays out a
 * bento grid (one lead image plus up to four supporting shots); with only
 * a single photo it falls back to one clean full-width image. The title
 * sits below the images, editorial-style, rather than over a zoomed crop.
 *
 * Plain <img> on purpose: next/image's optimizer is unreliable against the
 * dockerised dev server.
 */
export function TourGallery({
  photos,
  title,
  kicker,
  alt,
}: {
  photos: string[];
  title: string;
  kicker: string;
  alt: string;
}) {
  const shots = photos.slice(0, 5);
  const bento = shots.length >= 3;

  return (
    <header className="mx-auto max-w-[1100px] px-5 pt-6 md:px-10">
      {bento ? (
        <div className="grid grid-cols-2 gap-2 sm:h-[clamp(420px,52vh,540px)] sm:grid-cols-4 sm:grid-rows-2">
          {shots.map((src, i) => (
            <img
              key={src}
              src={src}
              alt={i === 0 ? alt : ""}
              loading={i === 0 ? "eager" : "lazy"}
              decoding="async"
              className={cn(
                "w-full rounded-lg object-cover",
                i === 0
                  ? "col-span-2 aspect-video sm:col-span-2 sm:row-span-2 sm:aspect-auto sm:h-full"
                  : "aspect-square sm:aspect-auto sm:h-full",
              )}
            />
          ))}
        </div>
      ) : (
        <img
          src={shots[0]}
          alt={alt}
          loading="eager"
          decoding="async"
          className="w-full rounded-lg object-cover"
          style={{ height: "clamp(360px, 50vh, 520px)" }}
        />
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
