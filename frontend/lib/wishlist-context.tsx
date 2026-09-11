"use client";

import { createContext, useCallback, useContext, useEffect, useState } from "react";
import { meApi } from "./api";
import { useSession } from "./session";

type WishlistContextValue = {
  tourIds: Set<number>;
  toggle: (tourId: number) => void;
  ready: boolean;
};

const WishlistContext = createContext<WishlistContextValue | null>(null);

// Stable identity for the signed-out case - a fresh `new Set()` each render
// would still be correct, but this avoids the allocation and gives
// consumers a referentially stable empty set to compare against.
const EMPTY_TOUR_IDS: Set<number> = new Set();

export function WishlistProvider({ children }: { children: React.ReactNode }) {
  const { client, token } = useSession();
  // Only ever holds the signed-in fetch result; the signed-out case is
  // derived below instead of synced into state via an effect.
  const [fetchedTourIds, setFetchedTourIds] = useState<Set<number>>(EMPTY_TOUR_IDS);
  const [fetchReady, setFetchReady] = useState(false);

  useEffect(() => {
    if (!client || !token) return; // nothing to fetch; `tourIds`/`ready` below already reflect signed-out
    let cancelled = false;
    meApi.wishlist
      .list(token)
      .then((items) => {
        if (!cancelled) setFetchedTourIds(new Set(items.map((i) => i.tourId)));
      })
      .finally(() => {
        if (!cancelled) setFetchReady(true);
      });
    return () => {
      cancelled = true;
    };
  }, [client, token]);

  const tourIds = client && token ? fetchedTourIds : EMPTY_TOUR_IDS;
  const ready = !client || !token ? true : fetchReady;

  const toggle = useCallback(
    (tourId: number) => {
      if (!token) return;
      setFetchedTourIds((prev) => {
        const next = new Set(prev);
        if (next.has(tourId)) {
          next.delete(tourId);
          meApi.wishlist.remove(token, tourId).catch(() => {});
        } else {
          next.add(tourId);
          meApi.wishlist.add(token, tourId).catch(() => {});
        }
        return next;
      });
    },
    [token],
  );

  return (
    <WishlistContext.Provider value={{ tourIds, toggle, ready }}>
      {children}
    </WishlistContext.Provider>
  );
}

export function useWishlist() {
  const ctx = useContext(WishlistContext);
  if (!ctx) throw new Error("useWishlist must be used inside WishlistProvider");
  return ctx;
}
