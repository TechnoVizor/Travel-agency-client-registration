"use client";

export type CookieConsent = "accepted" | "rejected";

const CONSENT_KEY = "farhaven.cookieConsent";
// The native "storage" event only fires in OTHER tabs, never the one that
// made the change - mirrors the pattern in lib/session.ts, so the banner,
// the footer link, and the /cookies page all stay in sync within one tab.
const CONSENT_EVENT = "farhaven:cookie-consent";

export function getCookieConsent(): CookieConsent | null {
  try {
    const raw = localStorage.getItem(CONSENT_KEY);
    return raw === "accepted" || raw === "rejected" ? raw : null;
  } catch {
    return null;
  }
}

export function setCookieConsent(value: CookieConsent) {
  try {
    localStorage.setItem(CONSENT_KEY, value);
    window.dispatchEvent(new Event(CONSENT_EVENT));
  } catch {
    /* storage unavailable, non-fatal */
  }
}

export function subscribeCookieConsent(onChange: () => void) {
  window.addEventListener("storage", onChange);
  window.addEventListener(CONSENT_EVENT, onChange);
  return () => {
    window.removeEventListener("storage", onChange);
    window.removeEventListener(CONSENT_EVENT, onChange);
  };
}
