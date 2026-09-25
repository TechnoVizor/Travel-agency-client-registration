"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import Image from "next/image";
import { useTranslations } from "next-intl";
import { HeroSearch } from "@/components/home/hero-search";
import { TextReveal } from "@/components/ui/text-reveal";
import { cn } from "@/lib/utils";

// Each clip ships two encodes: a 1280px-wide, audio-stripped desktop one
// (~1.3-3MB) and a 750px-wide one for small screens (~700KB-1.6MB) - see the
// <source media> pair below. Video always plays on every device; this is about
// what it costs to do that, not whether it plays at all.
const CLIPS = [
  {
    src: "/video/186115-877653483_large.mp4",
    mobileSrc: "/video/mobile/186115-877653483_large-mobile.mp4",
    poster: "/hero/186115-877653483_large-poster.jpg",
  },
  {
    src: "/video/244754_large.mp4",
    mobileSrc: "/video/mobile/244754_large-mobile.mp4",
    poster: "/hero/244754_large-poster.jpg",
  },
  {
    src: "/video/47213-451041047_large.mp4",
    mobileSrc: "/video/mobile/47213-451041047_large-mobile.mp4",
    poster: "/hero/47213-451041047_large-poster.jpg",
  },
  {
    src: "/video/59303-492700405_large.mp4",
    mobileSrc: "/video/mobile/59303-492700405_large-mobile.mp4",
    poster: "/hero/59303-492700405_large-poster.jpg",
  },
];

const AUTO_ADVANCE_MS = 7000;
// The next clip is fetched this long after the first one starts, not with it:
// both are multi-MB and the first paint should not compete with the second.
const WARM_NEXT_MS = 4000;

export function Hero() {
  const t = useTranslations("home");
  // `armed` = slides that have been on screen. A slide is only mounted once it
  // is armed (or, after videos start, is the next one), so the first paint
  // fetches exactly one poster instead of four posters plus two videos.
  const [{ index, armed }, setPos] = useState({ index: 0, armed: [0] });
  const [inView, setInView] = useState(true);
  const [videosOn, setVideosOn] = useState(false);
  const [warmNext, setWarmNext] = useState(false);

  const frameRef = useRef<HTMLDivElement>(null);
  const videosRef = useRef<Array<HTMLVideoElement | null>>([]);

  const moveTo = useCallback((next: (i: number) => number) => {
    setPos((p) => {
      const i = ((next(p.index) % CLIPS.length) + CLIPS.length) % CLIPS.length;
      return { index: i, armed: p.armed.includes(i) ? p.armed : [...p.armed, i] };
    });
  }, []);

  useEffect(() => {
    const timer = window.setInterval(() => moveTo((i) => i + 1), AUTO_ADVANCE_MS);
    return () => window.clearInterval(timer);
  }, [moveTo]);

  // The poster is the page's LCP element, so video stays off the network until
  // the page has loaded and gone idle. Starting it at hydration made two
  // multi-MB clips compete with the poster, fonts and card photos.
  useEffect(() => {
    let cancelled = false;
    const start = () => {
      if (!cancelled) setVideosOn(true);
    };
    // Safari has no requestIdleCallback.
    const whenIdle = () =>
      "requestIdleCallback" in window
        ? window.requestIdleCallback(start, { timeout: 2000 })
        : setTimeout(start, 1000);
    if (document.readyState === "complete") whenIdle();
    else window.addEventListener("load", whenIdle, { once: true });
    return () => {
      cancelled = true;
      window.removeEventListener("load", whenIdle);
    };
  }, []);

  useEffect(() => {
    if (!videosOn) return;
    const id = window.setTimeout(() => setWarmNext(true), WARM_NEXT_MS);
    return () => window.clearTimeout(id);
  }, [videosOn]);

  // A fixed pool of <video> elements, one per mounted slide, kept mounted once
  // created. Only the clip on screen plays; the rest stay paused so they
  // don't decode. The earlier version instead added a fresh <video> on
  // every transition — each new element re-fetched its 8-16 MB source, so
  // an open tab kept pulling hundreds of megabytes and stalling the main
  // thread every few seconds, which is what made the page scroll janky.
  useEffect(() => {
    videosRef.current.forEach((v, i) => {
      if (!v) return;
      if (i === index && inView) v.play().catch(() => {});
      else v.pause();
    });
  }, [index, inView, videosOn]);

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
          {CLIPS.map((clip, i) => {
            const mounted = armed.includes(i) || (warmNext && i === nextIndex);
            if (!mounted) return null;
            return (
              <div
                key={clip.src}
                className={cn(
                  "absolute inset-0 transition-opacity duration-700 ease-out",
                  i === index ? "opacity-100" : "opacity-0",
                )}
              >
                {/* Poster under the video: covers the gap until the first frame
                    decodes. Only the first is priority (the LCP element). */}
                <Image
                  src={clip.poster}
                  alt=""
                  fill
                  priority={i === 0}
                  quality={60}
                  // The frame is portrait on phones and object-cover crops the
                  // landscape poster to it, so ask for extra width there.
                  sizes="(max-width: 767px) 150vw, 90vw"
                  className="object-cover"
                />
                {videosOn && (
                  <video
                    ref={(el) => {
                      videosRef.current[i] = el;
                    }}
                    muted
                    loop
                    playsInline
                    preload="auto"
                    className="absolute inset-0 size-full object-cover"
                  >
                    {/* Portrait 4:5 clip exactly where the frame is 4:5 (below sm);
                        the 16:7 clip covers everything wider. */}
                    <source media="(max-width: 639px)" src={clip.mobileSrc} />
                    <source src={clip.src} />
                  </video>
                )}
              </div>
            );
          })}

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
                key={clip.src}
                type="button"
                aria-label={`Show clip ${i + 1}`}
                onClick={() => moveTo(() => i)}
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
