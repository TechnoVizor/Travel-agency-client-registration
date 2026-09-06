"use client";

import { Heart } from "lucide-react";
import { Tooltip } from "@/components/ui/tooltip";
import { useSession } from "@/lib/session";
import { useWishlist } from "@/lib/wishlist-context";
import { cn } from "@/lib/utils";

export function WishlistButton({ tourId }: { tourId: number }) {
  const { client } = useSession();
  const { tourIds, toggle } = useWishlist();

  if (!client) return null;

  const saved = tourIds.has(tourId);
  const label = saved ? "Remove from wishlist" : "Save to wishlist";

  return (
    <Tooltip label={label} side="left">
      <button
        type="button"
        onClick={(e) => {
          e.preventDefault();
          e.stopPropagation();
          toggle(tourId);
        }}
        aria-label={label}
        aria-pressed={saved}
        className="absolute right-3 top-3 flex size-8 items-center justify-center rounded-full bg-white/90 text-ink shadow-float transition-transform hover:scale-110"
      >
        <Heart
          className={cn("size-4", saved ? "fill-rausch text-rausch" : "text-ink")}
        />
      </button>
    </Tooltip>
  );
}
