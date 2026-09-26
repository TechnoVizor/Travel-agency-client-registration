"use client";

import { useState } from "react";
import { Link } from "@/lib/i18n/navigation";
import { useTranslations } from "next-intl";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Field } from "@/components/forms/field";
import { TURNSTILE_SLOT_CLASS, useTurnstile } from "@/components/forms/turnstile";
import { inquiriesApi, ApiError } from "@/lib/api";
import {
  isEmail,
  isValidName,
  looksLikeSpam,
  sanitizeMessage,
  sanitizeName,
  MESSAGE_MAX_LENGTH,
  MESSAGE_MIN_LENGTH,
  NAME_MAX_LENGTH,
  type FieldErrors,
} from "@/lib/validation";

// A submission this soon after the form mounted is almost certainly a bot
// script filling and posting the form instantly, not a person reading it.
const MIN_FILL_TIME_MS = 1500;

export function ContactForm() {
  const t = useTranslations("forms");
  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [message, setMessage] = useState("");
  // Honeypot: kept out of view for real visitors via the field's own
  // styling. Any bot that auto-fills every input in the form fills this
  // one too, which marks the submission as spam.
  const [website, setWebsite] = useState("");
  const [errors, setErrors] = useState<FieldErrors>({});
  const [submitting, setSubmitting] = useState(false);
  const [done, setDone] = useState(false);
  const [mountedAt] = useState(() => Date.now());
  const { slotRef: captchaSlotRef, solve: solveCaptcha } = useTurnstile();

  function validate(): boolean {
    const next: FieldErrors = {};
    const trimmedName = name.trim();
    const trimmedMessage = message.trim();

    if (!trimmedName) next.name = t("errNameRequiredShort");
    else if (trimmedName.length > NAME_MAX_LENGTH) next.name = t("errNameLong");
    else if (!isValidName(trimmedName)) next.name = t("errNameLetters");

    if (!isEmail(email)) next.email = t("errEmail");

    if (trimmedMessage.length < MESSAGE_MIN_LENGTH) {
      next.message = t("errMessageShort", { min: MESSAGE_MIN_LENGTH });
    } else if (trimmedMessage.length > MESSAGE_MAX_LENGTH) {
      next.message = t("errMessageLong");
    } else if (looksLikeSpam(trimmedName, trimmedMessage)) {
      next.message = t("errMessageLinks");
    }

    setErrors(next);
    return Object.keys(next).length === 0;
  }

  async function onSubmit(e: React.FormEvent) {
    e.preventDefault();
    if (website.trim() || Date.now() - mountedAt < MIN_FILL_TIME_MS) {
      // Silently drop bot traffic instead of surfacing an error that would
      // help a script figure out what tripped the check.
      setDone(true);
      return;
    }
    if (!validate()) return;
    setSubmitting(true);
    try {
      const turnstileToken = await solveCaptcha();
      await inquiriesApi.create({ name: name.trim(), email: email.trim(), message: message.trim(), turnstileToken });
      setDone(true);
    } catch (err) {
      const errorMessage =
        err instanceof ApiError ? err.message : t("submitError");
      toast.error(errorMessage);
    } finally {
      setSubmitting(false);
    }
  }

  if (done) {
    return (
      <div>
        <h2 className="text-xl font-bold text-ink">{t("contactDoneTitle")}</h2>
        <p className="mt-2 text-ink-muted">{t("contactDoneBody")}</p>
      </div>
    );
  }

  return (
    <form onSubmit={onSubmit} className="relative grid max-w-[460px] gap-6">
      {/* Honeypot: invisible to real visitors and hidden from assistive
          tech, but sitting right where a form-scraping bot expects a
          "website" field to fill in. Any value here marks the submission
          as spam. */}
      <div aria-hidden="true" className="absolute -left-[9999px] h-0 w-0 overflow-hidden">
        <label htmlFor="website">{t("honeypotLabel")}</label>
        <input
          id="website"
          name="website"
          type="text"
          tabIndex={-1}
          autoComplete="off"
          value={website}
          onChange={(e) => setWebsite(e.target.value)}
        />
      </div>

      <Field
        label={t("contactNameLabel")}
        name="name"
        placeholder={t("contactNamePlaceholder")}
        value={name}
        onChange={(e) => setName(sanitizeName(e.target.value))}
        error={errors.name}
        autoComplete="name"
        maxLength={NAME_MAX_LENGTH}
      />
      <Field
        label={t("emailLabel")}
        name="email"
        type="email"
        placeholder={t("contactEmailPlaceholder")}
        value={email}
        onChange={(e) => setEmail(e.target.value)}
        error={errors.email}
        autoComplete="email"
      />
      <label className="grid gap-1.5">
        <div className="flex items-baseline justify-between">
          <span className="text-[13px] text-ink-muted">{t("messageLabel")}</span>
          <span className="text-[12px] text-ink-muted-soft">
            {message.length} / {MESSAGE_MAX_LENGTH}
          </span>
        </div>
        <textarea
          value={message}
          onChange={(e) => setMessage(sanitizeMessage(e.target.value))}
          placeholder={t("messagePlaceholder")}
          rows={5}
          maxLength={MESSAGE_MAX_LENGTH}
          className="max-h-64 min-h-[120px] resize-y rounded-sm border border-hairline bg-transparent px-3 py-2.5 text-base text-ink outline-none transition-colors focus:border-ink"
        />
        {errors.message && <p className="text-sm text-destructive">{errors.message}</p>}
      </label>
      <div ref={captchaSlotRef} className={TURNSTILE_SLOT_CLASS} />
      <Button type="submit" size="cta" className="w-full" disabled={submitting}>
        {submitting ? t("sending") : t("sendMessage")}
      </Button>
      <p className="text-[13px] text-ink-muted">
        {t.rich("contactConsent", {
          privacy: (chunks) => (
            <Link href="/privacy" className="underline underline-offset-4">
              {chunks}
            </Link>
          ),
        })}
      </p>
    </form>
  );
}
