import { Star } from "lucide-react";
import { StarRating } from "@/components/tours/star-rating";
import { API_URL } from "@/lib/api";
import type { Hotel } from "@/lib/types";

/**
 * Real hotel listing (via Geoapify Places), not a placeholder. Plain <img> -
 * same call as tour-gallery.tsx: next/image's optimizer can't be pointed at
 * an arbitrary third-party CDN host without adding it to next.config.
 *
 * Links through our own /hotels/:id/redirect rather than a URL built here,
 * so the choice between the hotel's own site (when Geoapify has one) and a
 * Booking.com name search lives in one place (see handleHotelRedirect).
 */
export function HotelCard({ hotel }: { hotel: Hotel }) {
  const params = new URLSearchParams({ name: hotel.name });
  if (hotel.website) params.set("website", hotel.website);
  const href = `${API_URL}/api/v1/hotels/${encodeURIComponent(hotel.hotelId)}/redirect?${params}`;
  return (
    <a href={href} target="_blank" rel="noreferrer" className="group block">
      <div className="relative aspect-[4/3] overflow-hidden rounded-lg bg-surface-strong">
        {hotel.photoUrl ? (
          <img
            src={hotel.photoUrl}
            alt={hotel.name}
            loading="lazy"
            decoding="async"
            className="size-full object-cover transition-transform duration-500 ease-out group-hover:scale-105"
          />
        ) : (
          <span className="absolute inset-0 grid place-items-center text-[13px] text-ink-muted-soft">
            Photo
          </span>
        )}
      </div>

      <div className="pt-3">
        <h3 className="text-sm font-semibold text-ink">{hotel.name}</h3>
        {hotel.address && (
          <p className="mt-0.5 truncate text-xs text-ink-muted">{hotel.address}</p>
        )}
        <div className="mt-1.5 flex items-center gap-2">
          {!!hotel.starRating && (
            <StarRating value={hotel.starRating} size="size-3" />
          )}
          {!!hotel.rating && (
            <span className="flex items-center gap-1 text-xs text-ink">
              <Star className="size-3 fill-ink text-ink" />
              {hotel.rating.toFixed(1)}
              {!!hotel.reviewCount && (
                <span className="text-ink-muted">
                  ({hotel.reviewCount.toLocaleString("en-US")})
                </span>
              )}
            </span>
          )}
        </div>
      </div>
    </a>
  );
}
