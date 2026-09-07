"use client";

import { useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useTranslations } from "next-intl";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { StarRating } from "@/components/tours/star-rating";
import { ApiError, reviewsApi } from "@/lib/api";
import { useSession } from "@/lib/session";
import { cn } from "@/lib/utils";

/**
 * The review composer on the tour detail page. Signed-in travellers only
 * (one review per trip, enforced server-side); it POSTs to
 * /tours/:slug/reviews and calls router.refresh() so the new review, the
 * count and the average update on the same page without a reload.
 */
export function ReviewForm({
  slug,
  className,
}: {
  slug: string;
  className?: string;
}) {
  const t = useTranslations("tour");
  const router = useRouter();
  const { client, token, ready } = useSession();
  const [rating, setRating] = useState(0);
  const [text, setText] = useState("");
  const [submitting, setSubmitting] = useState(false);

  if (!ready) return null;

  if (!client || !token) {
    return (
      <p className={cn("text-sm text-ink-muted", className)}>
        {t("reviewSignedOut")}{" "}
        <Link href="/login" className="text-ink underline underline-offset-4">
          {t("signIn")}
        </Link>
      </p>
    );
  }

  async function onSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!rating) {
      toast(t("pickRating"));
      return;
    }
    if (text.trim().length < 10) {
      toast(t("reviewTooShort"));
      return;
    }
    setSubmitting(true);
    try {
      await reviewsApi.create(token!, slug, { rating, text: text.trim() });
      toast(t("reviewSubmitted"));
      setRating(0);
      setText("");
      router.refresh();
    } catch (err) {
      const msg =
        err instanceof ApiError ? err.message : t("reviewError");
      toast(msg);
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <form onSubmit={onSubmit} className={cn("grid gap-4", className)}>
      <StarInput value={rating} onChange={setRating} />

      <p className="text-xs text-ink-muted">
        {t("postingAs", { name: client.fullName })}
      </p>

      <textarea
        name="review"
        rows={4}
        required
        value={text}
        onChange={(e) => setText(e.target.value)}
        maxLength={2000}
        placeholder={t("howWasTrip")}
        className="w-full rounded-lg border border-hairline bg-transparent px-3 py-2 text-sm text-ink transition-colors placeholder:text-ink-muted-soft focus:border-ink focus:outline-none"
      />

      <Button
        type="submit"
        size="cta"
        disabled={submitting}
        className="w-fit px-8"
      >
        {t("postReview")}
      </Button>
    </form>
  );
}

/**
 * Half-star picker. The five full-star buttons carry the keyboard/AT
 * affordance (whole-star selection); a transparent left-half button per
 * star, out of the tab order, layers on mouse-only 0.5 precision.
 */
function StarInput({
  value,
  onChange,
}: {
  value: number;
  onChange: (v: number) => void;
}) {
  const t = useTranslations("tour");
  const [hover, setHover] = useState(0);
  const shown = hover || value;

  return (
    <div className="flex items-center gap-3">
      <div
        className="relative inline-flex"
        onMouseLeave={() => setHover(0)}
      >
        <StarRating value={shown} size="size-7" />
        <div className="absolute inset-0 flex gap-0.5">
          {[1, 2, 3, 4, 5].map((n) => (
            <span key={n} className="relative size-7">
              <button
                type="button"
                tabIndex={-1}
                aria-hidden
                aria-label={t("rateOutOf", { value: n - 0.5 })}
                onMouseEnter={() => setHover(n - 0.5)}
                onFocus={() => setHover(n - 0.5)}
                onClick={() => onChange(n - 0.5)}
                className="absolute inset-y-0 left-0 w-1/2"
              />
              <button
                type="button"
                aria-label={t("rateOutOf", { value: n })}
                aria-pressed={value === n}
                onMouseEnter={() => setHover(n)}
                onFocus={() => setHover(n)}
                onClick={() => onChange(n)}
                className="absolute inset-y-0 right-0 w-1/2 rounded-sm"
              />
            </span>
          ))}
        </div>
      </div>
      <span className="min-w-[3.5rem] text-sm tabular-nums text-ink-muted">
        {shown ? t("ratingValue", { value: shown.toFixed(1) }) : ""}
      </span>
    </div>
  );
}
