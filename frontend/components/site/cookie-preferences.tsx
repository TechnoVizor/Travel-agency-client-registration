"use client";

import { useEffect, useState } from "react";
import { useTranslations } from "next-intl";
import { Button } from "@/components/ui/button";
import {
  getCookieConsent,
  setCookieConsent,
  subscribeCookieConsent,
  type CookieConsent,
} from "@/lib/cookie-consent";

/** Lets a visitor see and change their cookie choice at any time, not just on first visit. */
export function CookiePreferences() {
  const t = useTranslations("cookieConsent");
  const [consent, setConsent] = useState<CookieConsent | null | undefined>(undefined);

  useEffect(() => {
    const sync = () => setConsent(getCookieConsent());
    sync();
    return subscribeCookieConsent(sync);
  }, []);

  const statusKey =
    consent === "accepted"
      ? "statusAccepted"
      : consent === "rejected"
        ? "statusRejected"
        : "statusUnset";

  return (
    <div className="rounded-xl border border-hairline p-5">
      <p className="text-sm font-medium text-ink" aria-live="polite">
        {consent === undefined ? " " : t(statusKey)}
      </p>
      <div className="mt-4 flex flex-wrap gap-2">
        <Button type="button" variant="outline" onClick={() => setCookieConsent("rejected")}>
          {t("reject")}
        </Button>
        <Button type="button" onClick={() => setCookieConsent("accepted")}>
          {t("accept")}
        </Button>
      </div>
    </div>
  );
}
