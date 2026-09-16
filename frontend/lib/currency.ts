"use client";

import { useSyncExternalStore } from "react";
import { hasFunctionalConsent, subscribeCookieyesConsent } from "@/lib/cookieyes";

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
 *  (#13, see lib/catalog.ts) and notifies every mounted useCurrency().
 *  Persisted a year only with Functional consent (CookieYes) - without it,
 *  still set so the current page/session reflects the pick immediately, but
 *  as a session cookie (no max-age) so it doesn't outlive the browser
 *  session, matching the /cookies policy copy ("ask again next visit"). */
export function writeCurrencyCookie(value: string) {
  const persist = hasFunctionalConsent();
  const maxAge = persist ? "; max-age=31536000" : "";
  document.cookie = `${COOKIE_NAME}=${value}; path=/${maxAge}; samesite=lax`;
  window.dispatchEvent(new Event(CURRENCY_EVENT));
}

// Tracks the last-seen consent state so a revoke (true -> false) can expire
// the persisted cookie, without a same-state re-fire (CookieYes re-emits its
// update event on every page load, not just on an actual banner action)
// wiping the session-scoped cookie writeCurrencyCookie() falls back to.
let lastFunctionalConsent: boolean | undefined;

function subscribeCurrency(onChange: () => void) {
  window.addEventListener(CURRENCY_EVENT, onChange);
  const unsubscribeConsent = subscribeCookieyesConsent(() => {
    const consent = hasFunctionalConsent();
    const revoked = lastFunctionalConsent === true && consent === false;
    lastFunctionalConsent = consent;
    if (revoked && readCurrencyCookie() !== DEFAULT_CURRENCY) {
      document.cookie = `${COOKIE_NAME}=; path=/; max-age=0; samesite=lax`;
      onChange();
    }
  });
  return () => {
    window.removeEventListener(CURRENCY_EVENT, onChange);
    unsubscribeConsent();
  };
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
