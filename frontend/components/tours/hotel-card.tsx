import { Star } from "lucide-react";
import { StarRating } from "@/components/tours/star-rating";
import { API_URL } from "@/lib/api";
import type { Hotel } from "@/lib/types";

/**
 * Real Booking.com listing (via StayAPI), not a placeholder. Plain <img> -
 * same call as tour-gallery.tsx: next/image's optimizer can't be pointed at
 * an arbitrary third-party CDN host without adding it to next.config, and
 * these come from whichever host Booking.com happens to serve from.
 *
 * Links through our own /hotels/:id/redirect rather than a URL built here:
 * StayAPI's search result only has a numeric hotel_id, not Booking.com's
 * real page slug - resolving that costs a separate API call, so it's done
 * server-side, lazily, only for a card a visitor actually clicks (pre-
 * fetching it for every card here would burn the free-tier request budget
 * on links most visitors never follow).
 */
export function HotelCard({ hotel }: { hotel: Hotel }) {
  const href = `${API_URL}/api/v1/hotels/${encodeURIComponent(hotel.hotelId)}/redirect?name=${encodeURIComponent(hotel.name)}`;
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
