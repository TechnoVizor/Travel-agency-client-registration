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
  // Once a choice exists, collapse to status + "Change your choice" instead of
  // leaving both buttons permanently on screen - with the buttons always up,
  // this card read as the dismissible banner having failed to go away.
  const [editing, setEditing] = useState(false);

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
  const decided = consent === "accepted" || consent === "rejected";

  function choose(value: CookieConsent) {
    setCookieConsent(value);
    setEditing(false);
  }

  return (
    <div className="rounded-xl border border-hairline p-5">
      <p className="text-sm font-medium text-ink" aria-live="polite">
        {consent === undefined ? " " : t(statusKey)}
      </p>
      {decided && !editing ? (
        <button
          type="button"
          onClick={() => setEditing(true)}
          className="mt-3 text-sm font-medium text-ink underline underline-offset-2"
        >
          {t("changeChoice")}
        </button>
      ) : (
        <div className="mt-4 flex flex-wrap gap-2">
          <Button type="button" variant="outline" onClick={() => choose("rejected")}>
            {t("reject")}
          </Button>
          <Button type="button" onClick={() => choose("accepted")}>
            {t("accept")}
          </Button>
        </div>
      )}
    </div>
  );
}
