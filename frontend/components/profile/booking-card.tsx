"use client";

import { useTranslations } from "next-intl";
import { PhotoPlate } from "@/components/photo-plate";
import { cn } from "@/lib/utils";
import type { Booking } from "@/lib/types";

function formatDate(iso: string) {
  return new Date(`${iso}T00:00:00`).toLocaleDateString("en-US", {
    month: "long",
    day: "numeric",
    year: "numeric",
  });
}

const STATUS_STYLES: Record<Booking["status"], string> = {
  pending: "border border-hairline text-ink-muted",
  confirmed: "bg-ink text-white",
  cancelled: "bg-surface-soft text-ink-muted-soft",
};

export function BookingCard({ booking }: { booking: Booking }) {
  const t = useTranslations("profile");

  const statusLabel =
    booking.status === "confirmed"
      ? t("bookingStatusConfirmed")
      : booking.status === "cancelled"
        ? t("bookingStatusCancelled")
        : t("bookingStatusPending");

  return (
    <div className="flex items-center gap-4 rounded-xl border border-hairline p-3">
      <PhotoPlate
        src={booking.tour.photoUrl}
        alt={booking.tour.title}
        ratio="1 / 1"
        sizes="64px"
        className="w-16 shrink-0"
      />

      <div className="min-w-0 flex-1">
        <p className="truncate text-sm font-semibold text-ink">
          {booking.tour.title}
        </p>
        <p className="truncate text-xs text-ink-muted">
          {booking.tour.country} ·{" "}
          {t("bookingDeparts", { date: formatDate(booking.startDate) })}
        </p>
        <p className="text-xs text-ink-muted">
          {t("bookingTravelers", { count: booking.travelers })}
        </p>
      </div>

      <span
        className={cn(
          "inline-flex h-6 shrink-0 items-center rounded-full px-2.5 text-xs font-medium",
          STATUS_STYLES[booking.status],
        )}
      >
        {statusLabel}
      </span>
    </div>
  );
}
