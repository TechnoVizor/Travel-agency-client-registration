"use client";

import { useState } from "react";
import Link from "next/link";
import { useTranslations } from "next-intl";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Field } from "@/components/forms/field";
import { GoogleButton } from "@/components/forms/google-button";
import { authApi, ApiError } from "@/lib/api";
import { saveSession } from "@/lib/session";
import { isEmail, type FieldErrors } from "@/lib/validation";

export function LoginForm({ onSwitch }: { onSwitch?: () => void } = {}) {
  const t = useTranslations("forms");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [errors, setErrors] = useState<FieldErrors>({});
  const [submitting, setSubmitting] = useState(false);
  const [done, setDone] = useState(false);

  function validate(): boolean {
    const next: FieldErrors = {};
    if (!isEmail(email)) next.email = t("errEmail");
    if (!password) next.password = t("errPasswordRequired");
    setErrors(next);
    return Object.keys(next).length === 0;
  }

  async function onSubmit(e: React.FormEvent) {
    e.preventDefault();
    if (!validate()) return;
    setSubmitting(true);
    try {
      const res = await authApi.login({ email: email.trim(), password });
      saveSession(res.token, res.client);
      window.dispatchEvent(new Event("storage"));
      setDone(true);
    } catch (err) {
      const message = err instanceof ApiError ? err.message : t("submitError");
      toast.error(message);
      setErrors({ password: message });
    } finally {
      setSubmitting(false);
    }
  }

  if (done) {
    return (
      <div>
        <h1 className="text-2xl font-bold text-ink">{t("loginDoneTitle")}</h1>
        <p className="mt-2 mb-8 text-ink-muted">
          {t("loginDoneBody", { email })}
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
          {t("loginTitle")}
        </h1>
        <p className="mt-1 text-ink-muted">{t("loginSubtitle")}</p>
      </div>

      <GoogleButton />

      <div className="flex items-center gap-3 text-[13px] text-ink-muted">
        <span className="h-px flex-1 bg-hairline" />
        {t("orDivider")}
        <span className="h-px flex-1 bg-hairline" />
      </div>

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
        placeholder={t("loginPasswordPlaceholder")}
        value={password}
        onChange={(e) => setPassword(e.target.value)}
        error={errors.password}
        autoComplete="current-password"
      />

      <Button type="submit" size="cta" className="w-full" disabled={submitting}>
        {submitting ? t("loggingIn") : t("loginTitle")}
      </Button>

      <p className="text-sm text-ink">
        {t("noAccount")}{" "}
        {onSwitch ? (
          <button type="button" onClick={onSwitch} className="underline">
            {t("createAccountLink")}
          </button>
        ) : (
          <Link href="/register" className="underline">
            {t("createAccountLink")}
          </Link>
        )}
      </p>
    </form>
  );
}
