"use client";

import { useState } from "react";
import Link from "next/link";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Field } from "@/components/forms/field";
import { GoogleButton } from "@/components/forms/google-button";
import { authApi, ApiError } from "@/lib/api";
import { saveSession } from "@/lib/session";
import { isEmail, type FieldErrors } from "@/lib/validation";

export function LoginForm({ onSwitch }: { onSwitch?: () => void } = {}) {
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [errors, setErrors] = useState<FieldErrors>({});
  const [submitting, setSubmitting] = useState(false);
  const [done, setDone] = useState(false);

  function validate(): boolean {
    const next: FieldErrors = {};
    if (!isEmail(email)) next.email = "Enter a valid email address";
    if (!password) next.password = "Enter your password";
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
      const message =
        err instanceof ApiError ? err.message : "Something went wrong. Try again.";
      toast.error(message);
      setErrors({ password: message });
    } finally {
      setSubmitting(false);
    }
  }

  if (done) {
    return (
      <div>
        <h1 className="text-2xl font-bold text-ink">Welcome back</h1>
        <p className="mt-2 mb-8 text-ink-muted">You&apos;re logged in as {email}.</p>
        <Link href="/" className="text-sm font-medium text-ink underline">
          Back to home
        </Link>
      </div>
    );
  }

  return (
    <form onSubmit={onSubmit} className="grid gap-6">
      <div>
        <h1 className="text-2xl font-bold tracking-tight text-ink">Log in</h1>
        <p className="mt-1 text-ink-muted">Welcome back to Farhaven.</p>
      </div>

      <GoogleButton />

      <div className="flex items-center gap-3 text-[13px] text-ink-muted">
        <span className="h-px flex-1 bg-hairline" />
        or
        <span className="h-px flex-1 bg-hairline" />
      </div>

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
        placeholder="Your password"
        value={password}
        onChange={(e) => setPassword(e.target.value)}
        error={errors.password}
        autoComplete="current-password"
      />

      <Button type="submit" size="cta" className="w-full" disabled={submitting}>
        {submitting ? "Logging in…" : "Log in"}
      </Button>

      <p className="text-sm text-ink">
        New to Farhaven?{" "}
        {onSwitch ? (
          <button type="button" onClick={onSwitch} className="underline">
            Create an account
          </button>
        ) : (
          <Link href="/register" className="underline">
            Create an account
          </Link>
        )}
      </p>
    </form>
  );
}
