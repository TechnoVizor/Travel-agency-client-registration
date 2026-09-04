"use client";

import { useState } from "react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Field } from "@/components/forms/field";
import { inquiriesApi, ApiError } from "@/lib/api";
import { isEmail, type FieldErrors } from "@/lib/validation";

export function ContactForm() {
  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [message, setMessage] = useState("");
  const [errors, setErrors] = useState<FieldErrors>({});
  const [submitting, setSubmitting] = useState(false);
  const [done, setDone] = useState(false);

  function validate(): boolean {
    const next: FieldErrors = {};
    if (!name.trim()) next.name = "Enter your name";
    if (!isEmail(email)) next.email = "Enter a valid email address";
    if (!message.trim()) next.message = "Enter a message";
    setErrors(next);
    return Object.keys(next).length === 0;
  }

  async function onSubmit(e: React.FormEvent) {
    e.preventDefault();
    if (!validate()) return;
    setSubmitting(true);
    try {
      await inquiriesApi.create({ name: name.trim(), email: email.trim(), message });
      setDone(true);
    } catch (err) {
      const message =
        err instanceof ApiError ? err.message : "Something went wrong. Try again.";
      toast.error(message);
    } finally {
      setSubmitting(false);
    }
  }

  if (done) {
    return (
      <div>
        <h2 className="text-xl font-bold text-ink">Message sent</h2>
        <p className="mt-2 text-ink-muted">We reply within one business day.</p>
      </div>
    );
  }

  return (
    <form onSubmit={onSubmit} className="grid max-w-[460px] gap-6">
      <Field
        label="Name"
        name="name"
        placeholder="Your name"
        value={name}
        onChange={(e) => setName(e.target.value)}
        error={errors.name}
        autoComplete="name"
      />
      <Field
        label="Email"
        name="email"
        type="email"
        placeholder="you@example.com"
        value={email}
        onChange={(e) => setEmail(e.target.value)}
        error={errors.email}
        autoComplete="email"
      />
      <label className="grid gap-1.5">
        <span className="text-[13px] text-ink-muted">Message</span>
        <textarea
          value={message}
          onChange={(e) => setMessage(e.target.value)}
          placeholder="How can we help?"
          rows={5}
          className="resize-y rounded-sm border border-hairline bg-transparent px-3 py-2.5 text-base text-ink outline-none focus:border-2 focus:border-ink"
        />
        {errors.message && <p className="text-sm text-destructive">{errors.message}</p>}
      </label>
      <Button type="submit" size="cta" className="w-full" disabled={submitting}>
        {submitting ? "Sending…" : "Send message"}
      </Button>
    </form>
  );
}
