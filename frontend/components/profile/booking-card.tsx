"use client";

import { useState } from "react";
import { useTranslations } from "next-intl";
import { toast } from "sonner";
import { Loader2 } from "lucide-react";
import { PhotoPlate } from "@/components/photo-plate";
import { ApiError, meApi } from "@/lib/api";
import { useSession } from "@/lib/session";
import { formatPrice } from "@/lib/format";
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
  confirmed: "bg-ink text-canvas",
  cancelled: "bg-surface-soft text-ink-muted-soft",
};

export function BookingCard({
  booking,
  onCancelled,
}: {
  booking: Booking;
  onCancelled: (updated: Booking) => void;
}) {
  const t = useTranslations("profile");
  const { token } = useSession();
  const [confirming, setConfirming] = useState(false);
  const [busy, setBusy] = useState(false);

  const statusLabel =
    booking.status === "confirmed"
      ? t("bookingStatusConfirmed")
      : booking.status === "cancelled"
        ? t("bookingStatusCancelled")
        : t("bookingStatusPending");

  async function cancel() {
    if (!token) return;
    setBusy(true);
    try {
      const updated = await meApi.bookings.cancel(token, booking.id);
      onCancelled(updated);
      toast(t("bookingCancelled"));
    } catch (err) {
      toast(err instanceof ApiError ? err.message : t("bookingCancelError"));
      setConfirming(false);
    } finally {
      setBusy(false);
    }
  }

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
          {t("bookingTravelers", { count: booking.travelers })} ·{" "}
          {t("bookingTotal", { total: formatPrice(booking.priceCents, booking.currency) })}
        </p>
      </div>

      <div className="flex shrink-0 flex-col items-end gap-2">
        <span
          className={cn(
            "inline-flex h-6 items-center rounded-full px-2.5 text-xs font-medium",
            STATUS_STYLES[booking.status],
          )}
        >
          {statusLabel}
        </span>

        {booking.status !== "cancelled" &&
          (confirming ? (
            <span className="flex items-center gap-2 text-xs">
              <button
                type="button"
                onClick={cancel}
                disabled={busy}
                className="inline-flex items-center gap-1 font-medium text-rausch underline underline-offset-2 disabled:opacity-60"
              >
                {busy && <Loader2 className="size-3 animate-spin" />}
                {t("bookingCancelConfirm")}
              </button>
              <button
                type="button"
                onClick={() => setConfirming(false)}
                disabled={busy}
                className="text-ink-muted hover:text-ink"
              >
                {t("bookingCancelKeep")}
              </button>
            </span>
          ) : (
            <button
              type="button"
              onClick={() => setConfirming(true)}
              className="text-xs text-ink-muted underline underline-offset-2 hover:text-ink"
            >
              {t("bookingCancel")}
            </button>
          ))}
      </div>
    </div>
  );
}
