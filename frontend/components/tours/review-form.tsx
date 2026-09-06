"use client";

import { useState } from "react";
import { useTranslations } from "next-intl";
import { toast } from "sonner";
import { Star } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { cn } from "@/lib/utils";

/**
 * The review composer on the tour detail page. A demo stub: it validates
 * that a rating and text are present, then confirms with a toast rather
 * than posting anywhere, mirroring GoogleButton. Real submission is gated
 * on a completed booking, which this front-end has no notion of.
 */
export function ReviewForm({ className }: { className?: string }) {
  const t = useTranslations("tour");
  const [rating, setRating] = useState(0);
  const [hover, setHover] = useState(0);

  function onSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!rating) {
      toast(t("pickRating"));
      return;
    }
    toast(t("reviewSubmitted"));
    event.currentTarget.reset();
    setRating(0);
  }

  const shown = hover || rating;

  return (
    <form onSubmit={onSubmit} className={cn("grid gap-4", className)}>
      <div
        className="flex items-center gap-1"
        onMouseLeave={() => setHover(0)}
      >
        {Array.from({ length: 5 }).map((_, i) => {
          const value = i + 1;
          return (
            <button
              key={value}
              type="button"
              aria-label={t("starAria", { count: value })}
              aria-pressed={rating === value}
              onMouseEnter={() => setHover(value)}
              onClick={() => setRating(value)}
              className="p-0.5"
            >
              <Star
                className={cn(
                  "size-6 transition-colors",
                  value <= shown
                    ? "fill-ink text-ink"
                    : "text-ink-muted-soft",
                )}
              />
            </button>
          );
        })}
      </div>

      <Input
        name="name"
        placeholder={t("yourName")}
        aria-label={t("yourName")}
        required
      />

      <textarea
        name="review"
        rows={4}
        required
        placeholder={t("howWasTrip")}
        className="w-full rounded-lg border border-hairline bg-transparent px-3 py-2 text-sm text-ink transition-colors placeholder:text-ink-muted-soft focus:border-ink focus:outline-none"
      />

      <Button type="submit" size="cta" className="w-fit px-8">
        {t("postReview")}
      </Button>
    </form>
  );
}
