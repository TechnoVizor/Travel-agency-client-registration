"use client";

import { Link } from "@/lib/i18n/navigation";
import { useTranslations } from "next-intl";
import { Star } from "lucide-react";
import { PhotoPlate } from "@/components/photo-plate";
import { WishlistButton } from "@/components/home/wishlist-button";
import { formatPrice } from "@/lib/format";
import type { Tour } from "@/lib/types";

export function TourCard({ tour }: { tour: Tour }) {
  const t = useTranslations("tour");
  return (
    <Link href={`/tours/${tour.slug}`} prefetch={false} className="reveal-up group block">
      <PhotoPlate
        src={tour.photoUrl}
        alt={tour.title}
        ratio="1 / 1"
        // Matches the 2 / 3 / 6 column grids the card is rendered in.
        sizes="(max-width: 640px) 50vw, (max-width: 1024px) 33vw, 17vw"
        className="transition duration-300 ease-out group-hover:-translate-y-1 group-hover:shadow-float"
      >
        {tour.featured && (
          <span className="absolute left-3 top-3 rounded-full bg-popover px-2.5 py-1 text-[11px] font-semibold text-ink shadow-float">
            {t("guestFavorite")}
          </span>
        )}
        <WishlistButton tourId={tour.id} />
      </PhotoPlate>

      <div className="pt-4">
        <div className="flex items-start justify-between gap-2">
          <h3 className="min-w-0 break-words text-base font-semibold text-ink">{tour.title}</h3>
          <span className="flex shrink-0 items-center gap-1 text-sm text-ink">
            <Star className="size-3 fill-ink text-ink" />
            {tour.rating.toFixed(2)}
          </span>
        </div>
        <p className="text-sm text-ink-muted">
          {tour.country} · {tour.durationDays} days
        </p>
        <p className="mt-1.5 text-sm text-ink">
          <span className="font-semibold">{formatPrice(tour.priceCents, tour.currency)}</span> trip
        </p>
      </div>
    </Link>
  );
}
