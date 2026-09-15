"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import { useTranslations } from "next-intl";
import Image from "next/image";
import { HeroSearch } from "@/components/home/hero-search";
import { TextReveal } from "@/components/ui/text-reveal";
import { cn } from "@/lib/utils";

const CLIPS = [
  "/video/186115-877653483_large.mp4",
  "/video/244754_large.mp4",
  "/video/47213-451041047_large.mp4",
  "/video/59303-492700405_large.mp4",
];

// Static frames pulled from each clip (ffmpeg, ~2s in), used in place of the
// video on small/narrow viewports - see the isVideo check below.
const POSTERS = [
  "/hero/186115-877653483_large-poster.jpg",
  "/hero/244754_large-poster.jpg",
  "/hero/47213-451041047_large-poster.jpg",
  "/hero/59303-492700405_large-poster.jpg",
];

const AUTO_ADVANCE_MS = 7000;

export function Hero() {
  const t = useTranslations("home");
  const [index, setIndex] = useState(0);
  const [inView, setInView] = useState(true);
  // The 4 clips are 8-17 MB each, and the video pool preloads two of them
  // up front - fine on desktop, but on mobile networks (what Lighthouse's
  // mobile run throttles to) that alone blew the page weight/LCP budget.
  // Default to the static poster (server-rendered, so no flash-of-video)
  // and only switch a real <video> in once we know we're on a wide-enough
  // viewport without a reduced-motion/data-saver preference.
  const [isVideo, setIsVideo] = useState(false);

  const frameRef = useRef<HTMLDivElement>(null);
  const videosRef = useRef<Array<HTMLVideoElement | null>>([]);

  useEffect(() => {
    const wide = window.matchMedia("(min-width: 768px)");
    const reduced = window.matchMedia("(prefers-reduced-motion: reduce)");
    const saveData =
      "connection" in navigator &&
      Boolean((navigator as { connection?: { saveData?: boolean } }).connection?.saveData);

    const update = () => setIsVideo(wide.matches && !reduced.matches && !saveData);
    update();

    wide.addEventListener("change", update);
    reduced.addEventListener("change", update);
    return () => {
      wide.removeEventListener("change", update);
      reduced.removeEventListener("change", update);
    };
  }, []);

  const goTo = useCallback((raw: number) => {
    setIndex(((raw % CLIPS.length) + CLIPS.length) % CLIPS.length);
  }, []);

  useEffect(() => {
    const timer = window.setInterval(
      () => setIndex((i) => (i + 1) % CLIPS.length),
      AUTO_ADVANCE_MS,
    );
    return () => window.clearInterval(timer);
  }, []);

  // A fixed pool of <video> elements, one per clip, mounted once and keyed
  // by source. Only the clip on screen plays; the rest stay paused so they
  // don't decode. The earlier version instead added a fresh <video> on
  // every transition — each new element re-fetched its 8-16 MB source, so
  // an open tab kept pulling hundreds of megabytes and stalling the main
  // thread every few seconds, which is what made the page scroll janky.
  useEffect(() => {
    if (!isVideo) return;
    videosRef.current.forEach((v, i) => {
      if (!v) return;
      if (i === index && inView) v.play().catch(() => {});
      else v.pause();
    });
  }, [index, inView, isVideo]);

  // Pause everything while the hero is scrolled out of the (long) home page.
  useEffect(() => {
    const el = frameRef.current;
    if (!el) return;
    const io = new IntersectionObserver(
      ([entry]) => setInView(entry.isIntersecting),
      { rootMargin: "200px" },
    );
    io.observe(el);
    return () => io.disconnect();
  }, []);

  const nextIndex = (index + 1) % CLIPS.length;

  return (
    <section className="px-5 pt-8 md:px-10 lg:px-20">
      <div>
        <div
          ref={frameRef}
          // 16/7 is a wide, short band on desktop - great for a frame that's
          // mostly image with an overlaid heading. At phone width the same
          // ratio comes out well under 200px tall, too short to fit the
          // 2-line heading + subtitle, so the last line was getting hidden
          // under the floating search bar (-mt-8 below). Taller on narrow
          // viewports, widening back out at sm/md.
          className="relative aspect-[4/5] overflow-hidden rounded-2xl bg-surface-strong sm:aspect-[16/9] md:aspect-[16/7]"
        >
          {POSTERS.map((src, i) => (
            <Image
              key={src}
              src={src}
              alt=""
              fill
              priority={i === 0}
              sizes="100vw"
              className={cn(
                "object-cover transition-opacity duration-700 ease-out",
                i === index ? "opacity-100" : "opacity-0",
              )}
            />
          ))}

          {/* Rendered after (so painted on top of) the posters above - an
              opaque, same-framed video fully occludes its matching poster,
              no need to fight over opacity between the two layers. */}
          {isVideo &&
            CLIPS.map((src, i) => (
              <video
                key={src}
                ref={(el) => {
                  videosRef.current[i] = el;
                }}
                src={src}
                muted
                loop
                playsInline
                // Only fetch the current clip up front; warm the next one so
                // its fade-in isn't a black frame. The rest load lazily the
                // first time they're shown.
                preload={i === index || i === nextIndex ? "auto" : "none"}
                className={cn(
                  "absolute inset-0 size-full object-cover transition-opacity duration-700 ease-out",
                  i === index ? "opacity-100" : "opacity-0",
                )}
              />
            ))}

          <div className="absolute inset-0 z-10 flex flex-col justify-center gap-5 bg-gradient-to-r from-black/45 to-transparent px-8 md:px-14 lg:px-16">
            <h1 className="tracking-display max-w-2xl text-3xl font-bold leading-[1.05] text-white md:text-5xl lg:text-6xl">
              <TextReveal text={t("heroTitle")} />
            </h1>
            <p className="max-w-md text-white/90">{t("heroSubtitle")}</p>
          </div>

          {/* Slim progress ticks: the current one fills over the auto-advance
              interval; the rest sit as quiet empty bars. No manual arrows,
              a hero doesn't need paging. */}
          <div className="absolute bottom-20 left-8 z-10 flex gap-2 md:left-14 lg:left-16">
            {CLIPS.map((clip, i) => (
              <button
                key={clip}
                type="button"
                aria-label={`Show clip ${i + 1}`}
                onClick={() => goTo(i)}
                className="h-1 w-9 overflow-hidden rounded-full bg-white/25"
              >
                <span
                  className={cn(
                    "block h-full rounded-full bg-white ease-linear",
                    i === index ? "w-full" : "w-0",
                  )}
                  style={{
                    transitionProperty: "width",
                    transitionDuration: i === index ? "7000ms" : "300ms",
                  }}
                />
              </button>
            ))}
          </div>
        </div>

        <div className="-mt-8 flex justify-center px-2">
          <div className="relative z-20 w-full max-w-[1040px]">
            <HeroSearch />
          </div>
        </div>
      </div>
    </section>
  );
}
