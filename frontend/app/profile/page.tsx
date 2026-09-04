"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { TourCard } from "@/components/home/tour-card";
import { AvatarUploader } from "@/components/profile/avatar-uploader";
import { ChangePasswordForm } from "@/components/profile/change-password-form";
import { meApi } from "@/lib/api";
import { useSession } from "@/lib/session";
import { useWishlist } from "@/lib/wishlist-context";
import type { TripHistoryEntry, WishlistItem } from "@/lib/types";

export default function ProfilePage() {
  const router = useRouter();
  const { client, token, ready } = useSession();
  const { tourIds } = useWishlist();
  const [wishlist, setWishlist] = useState<WishlistItem[]>([]);
  const [trips, setTrips] = useState<TripHistoryEntry[]>([]);

  useEffect(() => {
    if (ready && client === null) router.replace("/login");
  }, [ready, client, router]);

  useEffect(() => {
    if (!token) return;
    meApi.wishlist.list(token).then(setWishlist);
    meApi.trips.list(token).then(setTrips);
  }, [token]);

  if (!client) return null;

  const visibleWishlist = wishlist.filter((item) => tourIds.has(item.tourId));

  return (
    <div className="px-5 py-12 md:px-10 lg:px-20">
      <h1 className="text-3xl font-bold tracking-tight text-ink">Your profile</h1>
      <p className="mt-1 mb-10 text-ink-muted">{client.email}</p>

      <section className="border-b border-hairline pb-10">
        <h2 className="mb-4 text-lg font-semibold text-ink">Photo</h2>
        <AvatarUploader />
      </section>

      <section className="border-b border-hairline py-10">
        <h2 className="mb-4 text-lg font-semibold text-ink">Password</h2>
        <ChangePasswordForm />
      </section>

      <section className="border-b border-hairline py-10">
        <h2 className="mb-4 text-lg font-semibold text-ink">Wishlist</h2>
        {visibleWishlist.length === 0 ? (
          <p className="text-ink-muted">
            Nothing saved yet. Tap the heart on any tour to add it here.
          </p>
        ) : (
          <div className="grid grid-cols-2 gap-x-4 gap-y-8 sm:grid-cols-3 lg:grid-cols-6">
            {visibleWishlist.map((item) => (
              <TourCard key={item.id} tour={item.tour} />
            ))}
          </div>
        )}
      </section>

      <section className="pt-10">
        <h2 className="mb-4 text-lg font-semibold text-ink">Tours you&apos;ve been on</h2>
        {trips.length === 0 ? (
          <p className="text-ink-muted">No trips on record yet.</p>
        ) : (
          <div className="grid grid-cols-2 gap-x-4 gap-y-8 sm:grid-cols-3 lg:grid-cols-6">
            {trips.map((trip) => (
              <div key={trip.id}>
                <TourCard tour={trip.tour} />
                <p className="mt-1 text-xs text-ink-muted">Visited {trip.visitedOn}</p>
              </div>
            ))}
          </div>
        )}
      </section>
    </div>
  );
}
