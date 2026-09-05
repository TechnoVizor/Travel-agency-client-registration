"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import { HeroSearch } from "@/components/home/hero-search";
import { TextReveal } from "@/components/ui/text-reveal";
import { cn } from "@/lib/utils";

const CLIPS = [
  "/video/186115-877653483_large.mp4",
  "/video/244754_large.mp4",
  "/video/47213-451041047_large.mp4",
  "/video/59303-492700405_large.mp4",
];

const AUTO_ADVANCE_MS = 7000;
const TRANSITION_MS = 700;

type Layer = { id: number; index: number };

export function Hero() {
  const [index, setIndex] = useState(0);
  const [layers, setLayers] = useState<Layer[]>([{ id: 0, index: 0 }]);
  const [activeId, setActiveId] = useState(0);
  const nextLayerId = useRef(1);

  const goTo = useCallback((raw: number) => {
    const next = ((raw % CLIPS.length) + CLIPS.length) % CLIPS.length;
    const id = nextLayerId.current++;
    setIndex(next);
    setLayers((ls) => [...ls, { id, index: next }]);
    // mount the new layer at opacity 0 first, then flip it active a frame
    // later so the opacity/blur change is actually transitioned.
    requestAnimationFrame(() => requestAnimationFrame(() => setActiveId(id)));
    window.setTimeout(() => {
      setLayers((ls) => ls.filter((l) => l.id === id));
    }, TRANSITION_MS + 50);
  }, []);

  useEffect(() => {
    const t = window.setInterval(() => goTo(index + 1), AUTO_ADVANCE_MS);
    return () => window.clearInterval(t);
  }, [index, goTo]);

  return (
    <section className="px-5 pt-8 md:px-10 lg:px-20">
      <div>
        <div className="relative aspect-[16/7] overflow-hidden rounded-2xl bg-surface-strong">
          {layers.map((layer) => (
            <video
              key={layer.id}
              src={CLIPS[layer.index]}
              autoPlay
              muted
              loop
              playsInline
              className={cn(
                "absolute inset-0 size-full object-cover transition-all duration-700 ease-out",
                layer.id === activeId
                  ? "opacity-100 blur-none"
                  : "opacity-0 blur-lg",
              )}
            />
          ))}

          <div className="absolute inset-0 z-10 flex flex-col justify-center gap-5 bg-gradient-to-r from-black/45 to-transparent px-8 md:px-14 lg:px-16">
            <h1 className="tracking-display max-w-2xl text-3xl font-bold leading-[1.05] text-white md:text-5xl lg:text-6xl">
              <TextReveal text="Inspiration for future getaways" />
            </h1>
            <p className="max-w-md text-white/90">
              Small-group trips and tailor-made itineraries, planned by travelers
              who&apos;ve been there.
            </p>
          </div>

          {/* Slim progress ticks: the current one fills over the auto-advance
              interval; the rest sit as quiet empty bars. No manual arrows —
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
