"use client";

import { useEffect, useRef, useState } from "react";
import { ChevronLeft, ChevronRight, Quote } from "lucide-react";
import { StarRating } from "@/components/tours/star-rating";
import { TextReveal } from "@/components/ui/text-reveal";

type Review = { quote: string; author: string; trip: string; rating: string };

export function ReviewsCarousel({
  reviews,
  title,
}: {
  reviews: Review[];
  title: string;
}) {
  const scrollerRef = useRef<HTMLDivElement>(null);
  const [canPrev, setCanPrev] = useState(false);
  const [canNext, setCanNext] = useState(false);

  useEffect(() => {
    const el = scrollerRef.current;
    if (!el) return;

    const updateArrows = () => {
      setCanPrev(el.scrollLeft > 4);
      setCanNext(el.scrollLeft + el.clientWidth < el.scrollWidth - 4);
    };

    updateArrows();
    el.addEventListener("scroll", updateArrows, { passive: true });
    window.addEventListener("resize", updateArrows);
    return () => {
      el.removeEventListener("scroll", updateArrows);
      window.removeEventListener("resize", updateArrows);
    };
  }, [reviews]);

  const scrollByPage = (direction: 1 | -1) => {
    scrollerRef.current?.scrollBy({
      left: scrollerRef.current.clientWidth * 0.9 * direction,
      behavior: "smooth",
    });
  };

  const arrowClass =
    "absolute top-1/2 z-10 flex size-10 -translate-y-1/2 items-center justify-center rounded-full border border-hairline bg-popover text-ink opacity-0 shadow-float transition-all duration-200 hover:scale-105 hover:border-ink group-hover/reviews:opacity-100";

  return (
    <div>
      <h2 className="mb-6 text-2xl font-bold tracking-tight text-ink md:text-3xl">
        <TextReveal text={title} />
      </h2>

      <div className="group/reviews relative">
        <div
          ref={scrollerRef}
          className="no-scrollbar flex snap-x snap-mandatory gap-4 overflow-x-auto scroll-smooth"
        >
          {reviews.map((review) => (
            <div
              key={review.author}
              className="w-[85%] shrink-0 snap-start rounded-2xl border border-hairline p-6 sm:w-[calc(50%-8px)] lg:w-[calc(33.333%-11px)]"
            >
              <Quote className="size-5 text-ink-muted-soft" strokeWidth={1.75} />
              <p className="mt-4 text-sm text-ink-body">{review.quote}</p>
              <div className="mt-5 flex items-center justify-between gap-2">
                <div>
                  <div className="text-sm font-semibold text-ink">{review.author}</div>
                  <div className="text-xs text-ink-muted">{review.trip}</div>
                </div>
                <StarRating value={Number(review.rating)} />
              </div>
            </div>
          ))}
        </div>

        {canPrev && (
          <button
            type="button"
            onClick={() => scrollByPage(-1)}
            aria-label="Show previous reviews"
            className={`${arrowClass} left-0 -translate-x-1/2`}
          >
            <ChevronLeft className="size-5" />
          </button>
        )}
        {canNext && (
          <button
            type="button"
            onClick={() => scrollByPage(1)}
            aria-label="Show more reviews"
            className={`${arrowClass} right-0 translate-x-1/2`}
          >
            <ChevronRight className="size-5" />
          </button>
        )}
      </div>
    </div>
  );
}
