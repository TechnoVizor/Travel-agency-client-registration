"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import { ChevronLeft, ChevronRight } from "lucide-react";
import { HeroSearch } from "@/components/home/hero-search";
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
        <div className="relative aspect-[16/7] overflow-hidden rounded-xl bg-surface-strong">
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

          <div className="absolute inset-0 z-10 flex flex-col justify-center gap-4 bg-gradient-to-r from-black/45 to-transparent px-8 md:px-12">
            <h1 className="tracking-display max-w-xl text-3xl font-bold leading-[1.05] text-white md:text-[52px]">
              Inspiration for future getaways
            </h1>
            <p className="max-w-md text-white/90">
              Small-group trips and tailor-made itineraries, planned by travelers
              who&apos;ve been there.
            </p>
          </div>

          <button
            type="button"
            aria-label="Previous clip"
            onClick={() => goTo(index - 1)}
            className="absolute left-3 top-1/2 z-10 -translate-y-1/2 rounded-full bg-white/80 p-2 text-ink transition-colors hover:bg-white"
          >
            <ChevronLeft className="size-5" />
          </button>
          <button
            type="button"
            aria-label="Next clip"
            onClick={() => goTo(index + 1)}
            className="absolute right-3 top-1/2 z-10 -translate-y-1/2 rounded-full bg-white/80 p-2 text-ink transition-colors hover:bg-white"
          >
            <ChevronRight className="size-5" />
          </button>

          <div className="absolute bottom-20 left-1/2 z-10 flex -translate-x-1/2 gap-2">
            {CLIPS.map((clip, i) => (
              <button
                key={clip}
                type="button"
                aria-label={`Show clip ${i + 1}`}
                onClick={() => goTo(i)}
                className={cn(
                  "size-2 rounded-full transition-colors",
                  i === index ? "bg-white" : "bg-white/40 hover:bg-white/70",
                )}
              />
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
