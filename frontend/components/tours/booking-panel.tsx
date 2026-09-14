"use client";

import { useState } from "react";
import { Link } from "@/lib/i18n/navigation";
import { useTranslations } from "next-intl";
import { toast } from "sonner";
import { Popover } from "@base-ui/react/popover";
import { Check, Loader2, Users } from "lucide-react";
import { Button, buttonVariants } from "@/components/ui/button";
import { DatePicker } from "@/components/tours/date-picker";
import { GuestsPicker, guestsSummary } from "@/components/home/guests-picker";
import type { Guests } from "@/lib/search-dock-context";
import { ApiError, meApi } from "@/lib/api";
import { useSession } from "@/lib/session";
import { formatPrice } from "@/lib/format";
import type { Booking } from "@/lib/types";
import { cn } from "@/lib/utils";

function todayISO() {
  return new Date().toISOString().slice(0, 10);
}

function formatBookingDate(iso: string) {
  return new Date(`${iso}T00:00:00`).toLocaleDateString("en-US", {
    month: "long",
    day: "numeric",
    year: "numeric",
  });
}

const DEFAULT_GUESTS: Guests = { adults: 2, children: 0, infants: 0, pets: 0 };

/**
 * The tour page's price rail. Signed-out visitors keep the old
 * "reserve → register" hand-off (tag booking intent, no auth yet); signed-in
 * clients get a real date+travelers form that POSTs to /me/bookings and
 * swaps to an inline confirmation card on success.
 */
export function BookingPanel({
  tourId,
  tourSlug,
  priceCents,
  currency,
  durationDays,
  groupType,
}: {
  tourId: number;
  tourSlug: string;
  priceCents: number;
  currency?: string;
  durationDays: number;
  groupType: string;
}) {
  const t = useTranslations("tour");
  const ts = useTranslations("search");
  const { client, token, ready } = useSession();
  const [startDate, setStartDate] = useState(todayISO());
  const [guests, setGuests] = useState<Guests>(DEFAULT_GUESTS);
  const [guestsOpen, setGuestsOpen] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [booking, setBooking] = useState<Booking | null>(null);

  // Infants/pets don't count toward the traveler headcount the backend
  // validates (1-12), matching the search bar's own guests -> headcount rule.
  const travelers = guests.adults + guests.children;

  async function onReserve() {
    if (!token) return;
    setSubmitting(true);
    try {
      const created = await meApi.bookings.create(token, {
        tourId,
        travelers,
        startDate,
      });
      setBooking(created);
    } catch (err) {
      toast(err instanceof ApiError ? err.message : t("bookingError"));
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <div className="rounded-lg border border-hairline p-6 shadow-float">
      <div className="flex items-baseline gap-1.5">
        <span className="text-2xl font-bold text-ink">
          {formatPrice(priceCents, currency)}
        </span>
        <span className="text-sm text-ink-muted">{t("perPerson")}</span>
      </div>

      {booking ? (
        <div className="mt-4 rounded-lg border border-hairline bg-surface-soft p-4">
          <p className="flex items-center gap-2 text-sm font-semibold text-ink">
            <Check className="size-4 text-rausch" />
            {t("bookingConfirmedTitle")}
          </p>
          <p className="mt-1 text-sm text-ink-muted">
            {t("bookingConfirmedBody", {
              travelers: booking.travelers,
              date: formatBookingDate(booking.startDate),
            })}
          </p>
          <p className="mt-2 text-sm font-semibold text-ink">
            {t("bookingConfirmedTotal", {
              total: formatPrice(booking.priceCents, booking.currency ?? currency),
            })}
          </p>
        </div>
      ) : !ready ? null : client && token ? (
        <div className="mt-4 grid gap-3">
          <div className="grid gap-1 text-xs font-medium text-ink-muted">
            {t("startDateLabel")}
            <DatePicker
              value={startDate}
              onChange={setStartDate}
              label={t("startDateLabel")}
            />
          </div>

          <div className="grid gap-1 text-xs font-medium text-ink-muted">
            {t("travelersLabel")}
            <Popover.Root open={guestsOpen} onOpenChange={setGuestsOpen}>
              <Popover.Trigger
                aria-label={t("travelersLabel")}
                className="flex items-center gap-2 rounded-lg border border-hairline bg-transparent px-3 py-2 text-sm text-ink outline-none transition-colors hover:border-ink data-[popup-open]:border-ink"
              >
                <Users className="size-4 shrink-0 text-ink-muted" />
                {guestsSummary(guests, ts)}
              </Popover.Trigger>
              <Popover.Portal>
                <Popover.Positioner
                  side="bottom"
                  align="start"
                  sideOffset={8}
                  collisionAvoidance={{
                    side: "shift",
                    align: "shift",
                    fallbackAxisSide: "none",
                  }}
                  className="z-40 outline-none"
                >
                  <Popover.Popup
                    className={cn(
                      "w-72 overflow-hidden rounded-2xl border border-hairline bg-popover py-1 shadow-float outline-none",
                      "origin-[var(--transform-origin)] transition-[transform,opacity] duration-150 ease-out",
                      "data-[starting-style]:scale-95 data-[starting-style]:opacity-0",
                      "data-[ending-style]:scale-95 data-[ending-style]:opacity-0",
                    )}
                  >
                    <GuestsPicker guests={guests} onChange={setGuests} />
                  </Popover.Popup>
                </Popover.Positioner>
              </Popover.Portal>
            </Popover.Root>
          </div>

          <Button
            type="button"
            size="cta"
            onClick={onReserve}
            disabled={submitting || travelers < 1}
            className="w-full"
          >
            {submitting ? (
              <Loader2 className="size-4 animate-spin" />
            ) : (
              t("reserve")
            )}
          </Button>
        </div>
      ) : (
        <Link
          href={`/register?tour=${tourSlug}`}
          className={cn(buttonVariants({ size: "cta" }), "mt-4 w-full")}
        >
          {t("reserve")}
        </Link>
      )}

      {!booking && (
        <p className="mt-3 text-center text-sm text-ink-muted">
          {t("notChargedYet")}
        </p>
      )}
      <ul className="mt-5 grid gap-2 border-t border-hairline pt-5 font-mono text-xs text-ink-muted">
        <li>{t("freeCancellation")}</li>
        <li>{t("payLater")}</li>
        <li>
          {durationDays} days · {groupType}
        </li>
      </ul>
    </div>
  );
}
