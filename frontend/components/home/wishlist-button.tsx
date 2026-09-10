"use client";

import { Heart } from "lucide-react";
import { useTranslations } from "next-intl";
import { Tooltip } from "@/components/ui/tooltip";
import { useSession } from "@/lib/session";
import { useWishlist } from "@/lib/wishlist-context";
import { cn } from "@/lib/utils";

export function WishlistButton({ tourId }: { tourId: number }) {
  const t = useTranslations("profile");
  const { client } = useSession();
  const { tourIds, toggle } = useWishlist();

  if (!client) return null;

  const saved = tourIds.has(tourId);
  const label = saved ? t("wishlistRemove") : t("wishlistSave");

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
        className="absolute right-3 top-3 flex size-8 items-center justify-center rounded-full bg-popover/90 text-ink shadow-float transition-transform hover:scale-110"
      >
        <Heart
          className={cn("size-4", saved ? "fill-rausch text-rausch" : "text-ink")}
        />
      </button>
    </Tooltip>
  );
}
