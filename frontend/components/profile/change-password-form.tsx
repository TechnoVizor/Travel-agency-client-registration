"use client";

import { useState } from "react";
import { useTranslations } from "next-intl";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Field } from "@/components/forms/field";
import { ApiError, meApi } from "@/lib/api";
import { saveSession, useSession } from "@/lib/session";
import {
  passwordByteLength,
  PASSWORD_MAX_BYTES,
  PASSWORD_MIN_LENGTH,
  type FieldErrors,
} from "@/lib/validation";

export function ChangePasswordForm() {
  const t = useTranslations("profile");
  const { token, client, signOut } = useSession();
  const [currentPassword, setCurrentPassword] = useState("");
  const [newPassword, setNewPassword] = useState("");
  const [confirmPassword, setConfirmPassword] = useState("");
  const [errors, setErrors] = useState<FieldErrors>({});
  const [submitting, setSubmitting] = useState(false);
  const [signingOutAll, setSigningOutAll] = useState(false);

  function validate(): boolean {
    const next: FieldErrors = {};
    if (!currentPassword) next.currentPassword = t("errCurrentPasswordRequired");
    if (newPassword.length < PASSWORD_MIN_LENGTH) next.newPassword = t("errNewPasswordShort");
    else if (passwordByteLength(newPassword) > PASSWORD_MAX_BYTES) next.newPassword = t("errNewPasswordLong");
    if (confirmPassword !== newPassword) next.confirmPassword = t("errPasswordMismatch");
    setErrors(next);
    return Object.keys(next).length === 0;
  }

  async function onSubmit(e: React.FormEvent) {
    e.preventDefault();
    if (!token || !validate()) return;
    setSubmitting(true);
    try {
      const res = await meApi.changePassword(token, { currentPassword, newPassword });
      if (client) saveSession(res.token, client);
      toast.success(t("passwordUpdated"));
      setCurrentPassword("");
      setNewPassword("");
      setConfirmPassword("");
    } catch (err) {
      const message = err instanceof ApiError ? err.message : t("passwordUpdateError");
      toast.error(message);
    } finally {
      setSubmitting(false);
    }
  }

  async function onSignOutEverywhere() {
    if (!token) return;
    setSigningOutAll(true);
    try {
      await meApi.logoutAll(token);
      toast.success(t("signOutEverywhereSuccess"));
      signOut();
    } catch (err) {
      const message = err instanceof ApiError ? err.message : t("signOutEverywhereError");
      toast.error(message);
    } finally {
      setSigningOutAll(false);
    }
  }

  return (
    <form onSubmit={onSubmit} className="grid max-w-[420px] gap-4">
      <Field
        label={t("currentPasswordLabel")}
        name="currentPassword"
        type="password"
        value={currentPassword}
        onChange={(e) => setCurrentPassword(e.target.value)}
        error={errors.currentPassword}
        autoComplete="current-password"
      />
      <Field
        label={t("newPasswordLabel")}
        name="newPassword"
        type="password"
        value={newPassword}
        onChange={(e) => setNewPassword(e.target.value)}
        error={errors.newPassword}
        autoComplete="new-password"
      />
      <Field
        label={t("confirmPasswordLabel")}
        name="confirmPassword"
        type="password"
        value={confirmPassword}
        onChange={(e) => setConfirmPassword(e.target.value)}
        error={errors.confirmPassword}
        autoComplete="new-password"
      />
      <Button type="submit" variant="outline" size="pill" className="w-fit" disabled={submitting}>
        {submitting ? t("updatingPassword") : t("updatePassword")}
      </Button>
      <div className="mt-2 flex flex-wrap items-center gap-3 border-t border-border pt-4">
        <Button
          type="button"
          variant="ghost"
          size="pill"
          className="w-fit"
          disabled={signingOutAll}
          onClick={onSignOutEverywhere}
        >
          {signingOutAll ? t("signingOutEverywhere") : t("signOutEverywhereButton")}
        </Button>
        <p className="text-xs text-muted-foreground">{t("signOutEverywhereHint")}</p>
      </div>
    </form>
  );
}
