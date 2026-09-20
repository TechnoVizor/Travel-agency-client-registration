"use client";

import { useEffect, useSyncExternalStore } from "react";
import Script from "next/script";
import { hasAnalyticsConsent, subscribeCookieyesConsent } from "@/lib/cookieyes";

// GA4 measurement ID, inlined at build time. Set only for the production build
// (docker-compose.prod.yml): staging and local dev leave it unset, so their
// traffic never reaches the real property and this renders nothing.
const GA_ID = process.env.NEXT_PUBLIC_GA_MEASUREMENT_ID;

// Google Analytics, loaded only once the visitor accepts CookieYes' Analytics
// category, which is what the /cookies policy promises. No consent means no
// request to Google at all, so there is no Consent Mode to configure. GA4's
// enhanced measurement reports route changes on its own (history events), so
// no manual page_view tracking is needed for client-side navigation.
export function Analytics() {
  const consented = useSyncExternalStore(subscribeCookieyesConsent, hasAnalyticsConsent, () => false);

  // Google's documented switch: while it is true gtag.js sends nothing. It makes
  // withdrawing consent take effect at once, without a page reload.
  useEffect(() => {
    if (GA_ID) Object.assign(window, { [`ga-disable-${GA_ID}`]: !consented });
  }, [consented]);

  if (!GA_ID || !consented) return null;

  return (
    <>
      <Script src={`https://www.googletagmanager.com/gtag/js?id=${GA_ID}`} strategy="afterInteractive" />
      <Script id="ga-init" strategy="afterInteractive">
        {`window.dataLayer = window.dataLayer || [];
function gtag(){dataLayer.push(arguments);}
gtag('js', new Date());
gtag('config', '${GA_ID}');`}
      </Script>
    </>
  );
}
