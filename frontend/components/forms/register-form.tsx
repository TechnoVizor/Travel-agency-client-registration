"use client";

import { useState } from "react";
import { Link } from "@/lib/i18n/navigation";
import { useTranslations } from "next-intl";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Field } from "@/components/forms/field";
import { GoogleButton } from "@/components/forms/google-button";
import { TURNSTILE_SLOT_CLASS, useTurnstile } from "@/components/forms/turnstile";
import { authApi, ApiError } from "@/lib/api";
import { saveSession } from "@/lib/session";
import {
  isEmail,
  isValidName,
  passwordByteLength,
  sanitizeName,
  PASSWORD_MAX_BYTES,
  PASSWORD_MIN_LENGTH,
  type FieldErrors,
} from "@/lib/validation";

export function RegisterForm({
  defaultTour,
  onSwitch,
}: {
  defaultTour?: string;
  onSwitch?: () => void;
}) {
  const t = useTranslations("forms");
  const [fullName, setFullName] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [tour, setTour] = useState(defaultTour);
  const [errors, setErrors] = useState<FieldErrors>({});
  const [submitting, setSubmitting] = useState(false);
  const [done, setDone] = useState(false);
  const { slotRef: captchaSlotRef, solve: solveCaptcha } = useTurnstile();

  function validate(): boolean {
    const next: FieldErrors = {};
    const trimmedName = fullName.trim();
    if (!trimmedName) next.fullName = t("errNameRequired");
    else if (!isValidName(trimmedName)) next.fullName = t("errNameLetters");
    if (!isEmail(email)) next.email = t("errEmail");
    if (password.length < PASSWORD_MIN_LENGTH) next.password = t("errPasswordShort");
    else if (passwordByteLength(password) > PASSWORD_MAX_BYTES) next.password = t("errPasswordLong");
    setErrors(next);
    return Object.keys(next).length === 0;
  }

  async function onSubmit(e: React.FormEvent) {
    e.preventDefault();
    if (!validate()) return;
    setSubmitting(true);
    try {
      const turnstileToken = await solveCaptcha();
      const res = await authApi.register({
        fullName: fullName.trim(),
        email: email.trim(),
        password,
        travelers: 1,
        preferences: [],
        turnstileToken,
      });
      saveSession(res.token, res.client);
      window.dispatchEvent(new Event("storage"));
      setDone(true);
    } catch (err) {
      const message = err instanceof ApiError ? err.message : t("submitError");
      toast.error(message);
      if (err instanceof ApiError && err.status === 409) {
        setErrors({ email: message });
      }
    } finally {
      setSubmitting(false);
    }
  }

  if (done) {
    return (
      <div>
        <h1 className="text-2xl font-bold text-ink">{t("registerDoneTitle")}</h1>
        <p className="mt-2 mb-8 text-ink-muted">
          {t("registerDoneBody", { email })}
        </p>
        <Link href="/" className="text-sm font-medium text-ink underline">
          {t("backToHome")}
        </Link>
      </div>
    );
  }

  return (
    <form onSubmit={onSubmit} className="grid gap-6">
      <div>
        <h1 className="text-2xl font-bold tracking-tight text-ink">
          {t("registerTitle")}
        </h1>
        <p className="mt-1 text-ink-muted">{t("registerSubtitle")}</p>
      </div>

      {tour && (
        <div className="flex items-center justify-between rounded-sm bg-surface-soft px-4 py-3 text-sm">
          <span className="text-ink">
            {t("bookingInterest")} <strong>{tour.replace(/-/g, " ")}</strong>
          </span>
          <button
            type="button"
            onClick={() => setTour(undefined)}
            className="text-ink-muted underline"
          >
            {t("change")}
          </button>
        </div>
      )}

      <GoogleButton />

      <Field
        label={t("nameLabel")}
        name="fullName"
        placeholder={t("namePlaceholder")}
        value={fullName}
        onChange={(e) => setFullName(sanitizeName(e.target.value))}
        error={errors.fullName}
        autoComplete="name"
      />
      <Field
        label={t("emailLabel")}
        name="email"
        type="email"
        placeholder={t("emailPlaceholder")}
        value={email}
        onChange={(e) => setEmail(e.target.value)}
        error={errors.email}
        autoComplete="email"
      />
      <Field
        label={t("passwordLabel")}
        name="password"
        type="password"
        placeholder={t("registerPasswordPlaceholder")}
        value={password}
        onChange={(e) => setPassword(e.target.value)}
        error={errors.password}
        autoComplete="new-password"
      />

      <div ref={captchaSlotRef} className={TURNSTILE_SLOT_CLASS} />
      <Button type="submit" size="cta" className="w-full" disabled={submitting}>
        {submitting ? t("creatingAccount") : t("registerCta")}
      </Button>

      <p className="text-[13px] text-ink-muted">{t("emailNote")}</p>
      <p className="text-sm text-ink">
        {t("haveAccount")}{" "}
        {onSwitch ? (
          <button type="button" onClick={onSwitch} className="underline">
            {t("logInLink")}
          </button>
        ) : (
          <Link href="/login" className="underline">
            {t("logInLink")}
          </Link>
        )}
      </p>
    </form>
  );
}
