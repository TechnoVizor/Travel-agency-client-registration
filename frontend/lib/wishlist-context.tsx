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

export function WishlistProvider({ children }: { children: React.ReactNode }) {
  const { client, token } = useSession();
  const [tourIds, setTourIds] = useState<Set<number>>(new Set());
  const [ready, setReady] = useState(false);

  useEffect(() => {
    if (!client || !token) {
      setTourIds(new Set());
      setReady(true);
      return;
    }
    meApi.wishlist
      .list(token)
      .then((items) => setTourIds(new Set(items.map((i) => i.tourId))))
      .finally(() => setReady(true));
  }, [client, token]);

  const toggle = useCallback(
    (tourId: number) => {
      if (!token) return;
      setTourIds((prev) => {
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
