"use client";

import { useState } from "react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Field } from "@/components/forms/field";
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

  function validate(): boolean {
    const next: FieldErrors = {};
    const trimmedName = name.trim();
    const trimmedMessage = message.trim();

    if (!trimmedName) next.name = "Enter your name";
    else if (trimmedName.length > NAME_MAX_LENGTH) next.name = "Name is too long";
    else if (!isValidName(trimmedName)) next.name = "Name can only contain letters";

    if (!isEmail(email)) next.email = "Enter a valid email address";

    if (trimmedMessage.length < MESSAGE_MIN_LENGTH) {
      next.message = `Enter at least ${MESSAGE_MIN_LENGTH} characters`;
    } else if (trimmedMessage.length > MESSAGE_MAX_LENGTH) {
      next.message = "Message is too long";
    } else if (looksLikeSpam(trimmedName, trimmedMessage)) {
      next.message = "Please remove links from your message";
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
      await inquiriesApi.create({ name: name.trim(), email: email.trim(), message: message.trim() });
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
    <form onSubmit={onSubmit} className="relative grid max-w-[460px] gap-6">
      {/* Honeypot: invisible to real visitors and hidden from assistive
          tech, but sitting right where a form-scraping bot expects a
          "website" field to fill in. Any value here marks the submission
          as spam. */}
      <div aria-hidden="true" className="absolute -left-[9999px] h-0 w-0 overflow-hidden">
        <label htmlFor="website">Leave this field empty</label>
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
        label="Name"
        name="name"
        placeholder="Your name"
        value={name}
        onChange={(e) => setName(sanitizeName(e.target.value))}
        error={errors.name}
        autoComplete="name"
        maxLength={NAME_MAX_LENGTH}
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
        <div className="flex items-baseline justify-between">
          <span className="text-[13px] text-ink-muted">Message</span>
          <span className="text-[12px] text-ink-muted-soft">
            {message.length} / {MESSAGE_MAX_LENGTH}
          </span>
        </div>
        <textarea
          value={message}
          onChange={(e) => setMessage(sanitizeMessage(e.target.value))}
          placeholder="How can we help?"
          rows={5}
          maxLength={MESSAGE_MAX_LENGTH}
          className="max-h-64 min-h-[120px] resize-y rounded-sm border border-hairline bg-transparent px-3 py-2.5 text-base text-ink outline-none transition-colors focus:border-ink"
        />
        {errors.message && <p className="text-sm text-destructive">{errors.message}</p>}
      </label>
      <Button type="submit" size="cta" className="w-full" disabled={submitting}>
        {submitting ? "Sending…" : "Send message"}
      </Button>
    </form>
  );
}
