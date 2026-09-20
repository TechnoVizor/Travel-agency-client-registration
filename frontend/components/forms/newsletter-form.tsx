"use client";

import { useState } from "react";
import { useTranslations } from "next-intl";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { TURNSTILE_SLOT_CLASS, useTurnstile } from "@/components/forms/turnstile";
import { newsletterApi, ApiError } from "@/lib/api";
import { isEmail } from "@/lib/validation";

// Same anti-bot pair as ContactForm: a honeypot field scripts fill in but
// real visitors never see, plus a minimum time-on-page before a submission
// is trusted (a bot fills and posts the form near-instantly).
const MIN_FILL_TIME_MS = 1500;

export function NewsletterForm() {
  const t = useTranslations("footer");
  const tf = useTranslations("forms");
  const [email, setEmail] = useState("");
  const [website, setWebsite] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [done, setDone] = useState(false);
  const [mountedAt] = useState(() => Date.now());
  const { slotRef: captchaSlotRef, solve: solveCaptcha } = useTurnstile();

  async function onSubmit(e: React.FormEvent) {
    e.preventDefault();
    if (website.trim() || Date.now() - mountedAt < MIN_FILL_TIME_MS) {
      setDone(true);
      return;
    }
    if (!isEmail(email)) {
      setError(tf("errEmail"));
      return;
    }
    setError(null);
    setSubmitting(true);
    try {
      const turnstileToken = await solveCaptcha();
      await newsletterApi.subscribe({ email: email.trim(), turnstileToken });
      setDone(true);
    } catch (err) {
      setError(err instanceof ApiError ? err.message : t("newsletterError"));
    } finally {
      setSubmitting(false);
    }
  }

  if (done) {
    return <p className="text-sm text-ink-body">{t("newsletterDone")}</p>;
  }

  return (
    <form onSubmit={onSubmit} className="grid max-w-xs gap-2">
      {/* Honeypot: hidden off-screen, never reached by keyboard or a real
          visitor's eyes, but form-scraping bots fill in every input. */}
      <div aria-hidden="true" className="absolute -left-[9999px] h-0 w-0 overflow-hidden">
        <label htmlFor="newsletter-website">{t("newsletterHoneypotLabel")}</label>
        <input
          id="newsletter-website"
          name="website"
          type="text"
          tabIndex={-1}
          autoComplete="off"
          value={website}
          onChange={(e) => setWebsite(e.target.value)}
        />
      </div>

      <Input
        type="email"
        name="email"
        value={email}
        onChange={(e) => setEmail(e.target.value)}
        placeholder={t("newsletterPlaceholder")}
        aria-label={t("newsletterTitle")}
        aria-invalid={error ? true : undefined}
        autoComplete="email"
        className="h-10 rounded-lg border-hairline bg-canvas text-sm"
      />
      {error && <p className="text-sm text-destructive">{error}</p>}
      <div ref={captchaSlotRef} className={TURNSTILE_SLOT_CLASS} />
      <Button type="submit" size="pill" className="w-full" disabled={submitting}>
        {submitting ? t("newsletterSending") : t("newsletterButton")}
      </Button>
    </form>
  );
}
