"use client";

import { useSyncExternalStore } from "react";

const COOKIE_NAME = "currency";
const DEFAULT_CURRENCY = "USD";
// No native cookie-change event exists, so writeCurrencyCookie fires this
// itself - every useCurrency() instance (header switcher, profile page,
// anywhere else that reads it) re-renders together, same pattern as
// session.ts's SESSION_EVENT.
const CURRENCY_EVENT = "farhaven:currency";

export function readCurrencyCookie(): string {
  if (typeof document === "undefined") return DEFAULT_CURRENCY;
  const m = document.cookie.match(/(?:^|;\s*)currency=([^;]+)/);
  return m ? decodeURIComponent(m[1]) : DEFAULT_CURRENCY;
}

/** Task #31: stores the choice in a cookie the server catalogue also reads
 *  (#13, see lib/catalog.ts) and notifies every mounted useCurrency(). */
export function writeCurrencyCookie(value: string) {
  document.cookie = `${COOKIE_NAME}=${value}; path=/; max-age=31536000; samesite=lax`;
  window.dispatchEvent(new Event(CURRENCY_EVENT));
}

function subscribeCurrency(onChange: () => void) {
  window.addEventListener(CURRENCY_EVENT, onChange);
  return () => window.removeEventListener(CURRENCY_EVENT, onChange);
}

function getServerCurrencySnapshot() {
  return DEFAULT_CURRENCY;
}

/** Reactive read of the client-side currency choice. Components that fetch
 *  priced data directly from the client (bookings, wishlist, trip history -
 *  see meApi in lib/api.ts) should depend on this so they re-fetch when it
 *  changes; Server Components don't need it, they re-read the cookie on
 *  every request. */
export function useCurrency(): string {
  return useSyncExternalStore(subscribeCurrency, readCurrencyCookie, getServerCurrencySnapshot);
}
