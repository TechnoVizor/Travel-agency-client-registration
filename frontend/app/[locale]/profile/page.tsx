"use client";

import { useEffect, useState } from "react";
import { Link, useRouter } from "@/lib/i18n/navigation";
import { useTranslations } from "next-intl";
import { CalendarCheck, Compass, Heart } from "lucide-react";
import { TourCard } from "@/components/home/tour-card";
import { AvatarUploader } from "@/components/profile/avatar-uploader";
import { BookingCard } from "@/components/profile/booking-card";
import { ChangePasswordForm } from "@/components/profile/change-password-form";
import { buttonVariants } from "@/components/ui/button";
import { meApi } from "@/lib/api";
import { useCurrency } from "@/lib/currency";
import { useSession } from "@/lib/session";
import { useWishlist } from "@/lib/wishlist-context";
import { cn } from "@/lib/utils";
import type { Booking, TripHistoryEntry, WishlistItem } from "@/lib/types";

function EmptyState({
  icon: Icon,
  message,
  ctaLabel,
}: {
  icon: typeof Heart;
  message: string;
  ctaLabel: string;
}) {
  return (
    <div className="flex flex-col items-center gap-4 rounded-xl border border-hairline bg-surface-soft/40 py-14 text-center">
      <span className="grid size-12 place-items-center rounded-full border border-hairline text-ink-muted">
        <Icon className="size-5" strokeWidth={1.5} />
      </span>
      <p className="max-w-xs text-sm text-ink-muted">{message}</p>
      <Link href="/destinations" className={cn(buttonVariants({ variant: "outline", size: "pill" }))}>
        {ctaLabel}
      </Link>
    </div>
  );
}

export default function ProfilePage() {
  const t = useTranslations("profile");
  const router = useRouter();
  const { client, token, ready } = useSession();
  const { tourIds } = useWishlist();
  const currency = useCurrency();
  const [wishlist, setWishlist] = useState<WishlistItem[]>([]);
  const [trips, setTrips] = useState<TripHistoryEntry[]>([]);
  const [bookings, setBookings] = useState<Booking[]>([]);

  useEffect(() => {
    if (ready && client === null) router.replace("/login");
  }, [ready, client, router]);

  // Re-fetches on a currency switch too: these are client-side reads (see
  // withCurrency() in lib/api.ts), unlike the server-rendered catalogue
  // pages, which just re-read the cookie on their own next request.
  useEffect(() => {
    if (!token) return;
    meApi.wishlist.list(token).then(setWishlist);
    meApi.trips.list(token).then(setTrips);
    meApi.bookings.list(token).then(setBookings);
  }, [token, currency]);

  const handleBookingCancelled = (updated: Booking) =>
    setBookings((prev) => prev.map((b) => (b.id === updated.id ? updated : b)));

  if (!client) return null;

  const visibleWishlist = wishlist.filter((item) => tourIds.has(item.tourId));

  return (
    <div className="px-5 py-12 md:px-10 lg:px-20">
      <p className="mb-3 font-mono text-xs uppercase tracking-wider text-ink-muted">
        {t("eyebrow")}
      </p>
      <h1 className="tracking-display text-3xl font-bold text-ink md:text-4xl">
        {t("title")}
      </h1>
      <p className="mt-1 mb-10 text-ink-muted">{client.email}</p>

      <section className="border-b border-hairline pb-10">
        <h2 className="mb-4 text-lg font-semibold text-ink">{t("photoTitle")}</h2>
        <AvatarUploader />
      </section>

      {!client.googleLinked && (
        <section className="border-b border-hairline py-10">
          <h2 className="mb-4 text-lg font-semibold text-ink">{t("passwordTitle")}</h2>
          <ChangePasswordForm />
        </section>
      )}

      <section className="border-b border-hairline py-10">
        <div className="mb-4 flex items-baseline gap-2">
          <h2 className="text-lg font-semibold text-ink">{t("bookingsTitle")}</h2>
          {bookings.length > 0 && (
            <span className="text-sm text-ink-muted">{bookings.length}</span>
          )}
        </div>
        {bookings.length === 0 ? (
          <EmptyState
            icon={CalendarCheck}
            message={t("bookingsEmpty")}
            ctaLabel={t("bookingsEmptyCta")}
          />
        ) : (
          <div className="grid max-w-2xl gap-3">
            {bookings.map((booking) => (
              <BookingCard
                key={booking.id}
                booking={booking}
                onCancelled={handleBookingCancelled}
              />
            ))}
          </div>
        )}
      </section>

      <section className="border-b border-hairline py-10">
        <div className="mb-4 flex items-baseline gap-2">
          <h2 className="text-lg font-semibold text-ink">{t("wishlistTitle")}</h2>
          {visibleWishlist.length > 0 && (
            <span className="text-sm text-ink-muted">{visibleWishlist.length}</span>
          )}
        </div>
        {visibleWishlist.length === 0 ? (
          <EmptyState icon={Heart} message={t("wishlistEmpty")} ctaLabel={t("wishlistEmptyCta")} />
        ) : (
          <div className="grid grid-cols-2 gap-x-4 gap-y-8 sm:grid-cols-3 lg:grid-cols-6">
            {visibleWishlist.map((item) => (
              <TourCard key={item.id} tour={item.tour} />
            ))}
          </div>
        )}
      </section>

      <section className="pt-10">
        <div className="mb-4 flex items-baseline gap-2">
          <h2 className="text-lg font-semibold text-ink">{t("tripsTitle")}</h2>
          {trips.length > 0 && <span className="text-sm text-ink-muted">{trips.length}</span>}
        </div>
        {trips.length === 0 ? (
          <EmptyState icon={Compass} message={t("tripsEmpty")} ctaLabel={t("tripsEmptyCta")} />
        ) : (
          <div className="grid grid-cols-2 gap-x-4 gap-y-8 sm:grid-cols-3 lg:grid-cols-6">
            {trips.map((trip) => (
              <div key={trip.id}>
                <TourCard tour={trip.tour} />
                <p className="mt-1 text-xs text-ink-muted">{t("visitedOn", { date: trip.visitedOn })}</p>
              </div>
            ))}
          </div>
        )}
      </section>
    </div>
  );
}
