"use client";

import { useEffect, useState } from "react";
import { useTranslations } from "next-intl";
import { Link } from "@/lib/i18n/navigation";
import { Button } from "@/components/ui/button";
import {
  getCookieConsent,
  setCookieConsent,
  subscribeCookieConsent,
} from "@/lib/cookie-consent";

/**
 * Bottom consent banner shown until the visitor makes a choice. Starts
 * hidden on both server and client render (localStorage isn't readable
 * during SSR/hydration) and reveals itself in an effect once we know
 * there's no stored choice yet - same "don't touch localStorage before
 * mount" rule lib/session.ts follows.
 */
export function CookieConsentBanner() {
  const t = useTranslations("cookieConsent");
  const [visible, setVisible] = useState(false);

  useEffect(() => {
    const sync = () => setVisible(getCookieConsent() === null);
    sync();
    return subscribeCookieConsent(sync);
  }, []);

  if (!visible) return null;

  return (
    <div
      role="dialog"
      aria-live="polite"
      aria-label={t("policyLink")}
      className="fixed inset-x-0 bottom-0 z-50 px-5 pb-5 md:px-10"
    >
      <div className="mx-auto flex max-w-3xl flex-col gap-4 rounded-xl border border-hairline bg-popover p-5 shadow-float sm:flex-row sm:items-center sm:justify-between">
        <p className="text-sm text-ink-body">
          {t("message")}{" "}
          <Link href="/cookies" className="font-medium text-ink underline underline-offset-2">
            {t("policyLink")}
          </Link>
        </p>
        <div className="flex shrink-0 gap-2">
          <Button
            type="button"
            variant="outline"
            size="sm"
            onClick={() => setCookieConsent("rejected")}
          >
            {t("reject")}
          </Button>
          <Button type="button" size="sm" onClick={() => setCookieConsent("accepted")}>
            {t("accept")}
          </Button>
        </div>
      </div>
    </div>
  );
}
