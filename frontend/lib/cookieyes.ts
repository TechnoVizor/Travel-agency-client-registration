"use client";

// Thin reader around the CookieYes consent-management script (loaded via
// <Script id="cookieyes"> in app/[locale]/layout.tsx). CookieYes owns the
// banner UI and the actual consent record (its own cookie) - this module
// only answers "did the visitor opt into category X": Functional gates our
// own currency cookie (lib/currency.ts) and Analytics gates Google Analytics
// (components/site/analytics.tsx). See CookieYes' docs
// for the event/API shape: getCkyConsent() (sync read, only valid after
// "cookieyes_banner_load" has fired once) and the "cookieyes_consent_update"
// event (fires on every user interaction and on each subsequent page load).
type CkyConsent = { categories?: { functional?: boolean; analytics?: boolean } };

declare global {
  interface Window {
    getCkyConsent?: () => CkyConsent | undefined;
  }
}

export function hasFunctionalConsent(): boolean {
  if (typeof window === "undefined") return false;
  return window.getCkyConsent?.()?.categories?.functional === true;
}

export function hasAnalyticsConsent(): boolean {
  if (typeof window === "undefined") return false;
  return window.getCkyConsent?.()?.categories?.analytics === true;
}

// CookieYes dispatches both events on `document` and they do not bubble, so a
// listener on `window` is never called.
export function subscribeCookieyesConsent(onChange: () => void) {
  document.addEventListener("cookieyes_consent_update", onChange);
  document.addEventListener("cookieyes_banner_load", onChange);
  return () => {
    document.removeEventListener("cookieyes_consent_update", onChange);
    document.removeEventListener("cookieyes_banner_load", onChange);
  };
}
