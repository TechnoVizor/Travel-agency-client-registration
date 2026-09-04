"use client";

import { useRef } from "react";
import { ChevronRight } from "lucide-react";
import { TourCard } from "@/components/home/tour-card";
import type { Tour } from "@/lib/types";

export function TourCarousel({ tours }: { tours: Tour[] }) {
  const scrollerRef = useRef<HTMLDivElement>(null);

  const scrollNext = () => {
    scrollerRef.current?.scrollBy({
      left: scrollerRef.current.clientWidth * 0.9,
      behavior: "smooth",
    });
  };

  return (
    <div className="group/tours relative">
      <div
        ref={scrollerRef}
        className="no-scrollbar flex snap-x snap-mandatory gap-4 overflow-x-auto scroll-smooth"
      >
        {tours.map((tour) => (
          <div
            key={tour.id}
            className="w-[calc(50%-8px)] shrink-0 snap-start sm:w-[calc(33.333%-11px)] lg:w-[calc(16.666%-14px)]"
          >
            <TourCard tour={tour} />
          </div>
        ))}
      </div>

      <button
        type="button"
        onClick={scrollNext}
        aria-label="Show more tours"
        className="absolute right-0 top-1/2 flex size-10 -translate-y-1/2 items-center justify-center rounded-full bg-white text-ink opacity-0 shadow-float transition-opacity duration-200 hover:scale-105 group-hover/tours:opacity-100"
      >
        <ChevronRight className="size-5" />
      </button>
    </div>
  );
}
