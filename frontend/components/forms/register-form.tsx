"use client";

import { useState } from "react";
import Link from "next/link";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Field } from "@/components/forms/field";
import { GoogleButton } from "@/components/forms/google-button";
import { authApi, ApiError } from "@/lib/api";
import { saveSession } from "@/lib/session";
import { isEmail, isValidName, sanitizeName, type FieldErrors } from "@/lib/validation";

export function RegisterForm({
  defaultTour,
  onSwitch,
}: {
  defaultTour?: string;
  onSwitch?: () => void;
}) {
  const [fullName, setFullName] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [tour, setTour] = useState(defaultTour);
  const [errors, setErrors] = useState<FieldErrors>({});
  const [submitting, setSubmitting] = useState(false);
  const [done, setDone] = useState(false);

  function validate(): boolean {
    const next: FieldErrors = {};
    const trimmedName = fullName.trim();
    if (!trimmedName) next.fullName = "Enter your full name";
    else if (!isValidName(trimmedName)) next.fullName = "Name can only contain letters";
    if (!isEmail(email)) next.email = "Enter a valid email address";
    if (password.length < 8) next.password = "Use at least 8 characters";
    setErrors(next);
    return Object.keys(next).length === 0;
  }

  async function onSubmit(e: React.FormEvent) {
    e.preventDefault();
    if (!validate()) return;
    setSubmitting(true);
    try {
      const res = await authApi.register({
        fullName: fullName.trim(),
        email: email.trim(),
        password,
        travelers: 1,
        preferences: [],
      });
      saveSession(res.token, res.client);
      window.dispatchEvent(new Event("storage"));
      setDone(true);
    } catch (err) {
      const message =
        err instanceof ApiError ? err.message : "Something went wrong. Try again.";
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
        <h1 className="text-2xl font-bold text-ink">You&apos;re all set</h1>
        <p className="mt-2 mb-8 text-ink-muted">
          Check {email} to confirm your email. We&apos;ll send trip details there.
        </p>
        <Link href="/" className="text-sm font-medium text-ink underline">
          Back to home
        </Link>
      </div>
    );
  }

  return (
    <form onSubmit={onSubmit} className="grid gap-6">
      <div>
        <h1 className="text-2xl font-bold tracking-tight text-ink">
          Create your account
        </h1>
        <p className="mt-1 text-ink-muted">Free to join. Takes less than a minute.</p>
      </div>

      {tour && (
        <div className="flex items-center justify-between rounded-sm bg-surface-soft px-4 py-3 text-sm">
          <span className="text-ink">
            Booking interest: <strong>{tour.replace(/-/g, " ")}</strong>
          </span>
          <button
            type="button"
            onClick={() => setTour(undefined)}
            className="text-ink-muted underline"
          >
            Change
          </button>
        </div>
      )}

      <GoogleButton />

      <div className="flex items-center gap-3 text-[13px] text-ink-muted">
        <span className="h-px flex-1 bg-hairline" />
        or
        <span className="h-px flex-1 bg-hairline" />
      </div>

      <Field
        label="Full name"
        name="fullName"
        placeholder="Jamie Rivera"
        value={fullName}
        onChange={(e) => setFullName(sanitizeName(e.target.value))}
        error={errors.fullName}
        autoComplete="name"
      />
      <Field
        label="Email"
        name="email"
        type="email"
        placeholder="jamie@example.com"
        value={email}
        onChange={(e) => setEmail(e.target.value)}
        error={errors.email}
        autoComplete="email"
      />
      <Field
        label="Password"
        name="password"
        type="password"
        placeholder="At least 8 characters"
        value={password}
        onChange={(e) => setPassword(e.target.value)}
        error={errors.password}
        autoComplete="new-password"
      />

      <Button type="submit" size="cta" className="w-full" disabled={submitting}>
        {submitting ? "Creating account…" : "Create account"}
      </Button>

      <p className="text-[13px] text-ink-muted">
        We&apos;ll only use your email to send trip confirmations.
      </p>
      <p className="text-sm text-ink">
        Already have an account?{" "}
        {onSwitch ? (
          <button type="button" onClick={onSwitch} className="underline">
            Log in
          </button>
        ) : (
          <Link href="/login" className="underline">
            Log in
          </Link>
        )}
      </p>
    </form>
  );
}
