"use client";

import { useEffect, useRef, useState } from "react";
import { Link } from "@/lib/i18n/navigation";
import { ChevronLeft, ChevronRight } from "lucide-react";
import { TourCard } from "@/components/home/tour-card";
import { TextReveal } from "@/components/ui/text-reveal";
import type { Tour } from "@/lib/types";

export function TourCarousel({
  tours,
  title,
  seeAllHref,
  seeAllLabel = "See all",
}: {
  tours: Tour[];
  title: string;
  seeAllHref?: string;
  seeAllLabel?: string;
}) {
  const scrollerRef = useRef<HTMLDivElement>(null);
  const [canPrev, setCanPrev] = useState(false);
  const [canNext, setCanNext] = useState(false);
  // Cards are photo (1:1) + text below, so centering on the card's full
  // height would sit the arrows too low. Measure the actual photo height,
  // same as the card's width, since the ratio is square, and center on
  // that instead.
  const [photoCenter, setPhotoCenter] = useState<number | null>(null);

  useEffect(() => {
    const el = scrollerRef.current;
    if (!el) return;

    const updateArrows = () => {
      setCanPrev(el.scrollLeft > 4);
      setCanNext(el.scrollLeft + el.clientWidth < el.scrollWidth - 4);
      const firstCard = el.firstElementChild as HTMLElement | null;
      if (firstCard) setPhotoCenter(firstCard.offsetWidth / 2);
    };

    updateArrows();
    el.addEventListener("scroll", updateArrows, { passive: true });
    window.addEventListener("resize", updateArrows);
    return () => {
      el.removeEventListener("scroll", updateArrows);
      window.removeEventListener("resize", updateArrows);
    };
  }, [tours]);

  const scrollByPage = (direction: 1 | -1) => {
    scrollerRef.current?.scrollBy({
      left: scrollerRef.current.clientWidth * 0.9 * direction,
      behavior: "smooth",
    });
  };

  const arrowClass =
    "absolute top-1/2 z-10 flex size-10 -translate-y-1/2 items-center justify-center rounded-full border border-hairline bg-popover text-ink opacity-0 shadow-float transition-all duration-200 hover:scale-105 hover:border-ink group-hover/tours:opacity-100";

  return (
    <div>
      <div className="mb-6 flex items-baseline justify-between">
        <h2 className="text-2xl font-bold tracking-tight text-ink">
          <TextReveal text={title} />
        </h2>
        {seeAllHref && (
          <Link
            href={seeAllHref}
            className="text-sm font-medium text-ink underline-offset-4 hover:underline"
          >
            {seeAllLabel}
          </Link>
        )}
      </div>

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

        {canPrev && (
          <button
            type="button"
            onClick={() => scrollByPage(-1)}
            aria-label="Show previous tours"
            style={photoCenter !== null ? { top: photoCenter } : undefined}
            className={`${arrowClass} left-0 -translate-x-1/2`}
          >
            <ChevronLeft className="size-5" />
          </button>
        )}
        {canNext && (
          <button
            type="button"
            onClick={() => scrollByPage(1)}
            aria-label="Show more tours"
            style={photoCenter !== null ? { top: photoCenter } : undefined}
            className={`${arrowClass} right-0 translate-x-1/2`}
          >
            <ChevronRight className="size-5" />
          </button>
        )}
      </div>
    </div>
  );
}
