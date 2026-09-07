"use client";

import { useState } from "react";
import { useTranslations } from "next-intl";
import { toast } from "sonner";
import { StarRating } from "@/components/tours/star-rating";
import { ApiError, translateApi } from "@/lib/api";
import type { Review } from "@/lib/types";

/**
 * One review row. When the review's detected language differs from the
 * viewer's locale it offers a "Translate" toggle: the first click fetches a
 * translation (cached in state for the session), later clicks flip between
 * the translation and the original.
 */
export function ReviewCard({
  review,
  locale,
}: {
  review: Review;
  locale: string;
}) {
  const t = useTranslations("tour");
  const [translated, setTranslated] = useState<string | null>(null);
  const [showTranslation, setShowTranslation] = useState(false);
  const [loading, setLoading] = useState(false);

  const initials = review.authorName
    .split(" ")
    .map((w) => w[0])
    .slice(0, 2)
    .join("");

  const foreign = !!review.lang && review.lang !== locale;
  const langName = displayLanguage(review.lang, locale);

  async function onToggle() {
    if (translated !== null) {
      setShowTranslation((v) => !v);
      return;
    }
    setLoading(true);
    try {
      const res = await translateApi.translate({
        text: review.text,
        source: review.lang!,
        target: locale,
      });
      setTranslated(res.text);
      setShowTranslation(true);
    } catch (err) {
      toast(err instanceof ApiError ? err.message : t("translateError"));
    } finally {
      setLoading(false);
    }
  }

  const showingTranslation = showTranslation && translated !== null;
  const body = showingTranslation ? translated : review.text;

  const label = loading
    ? t("translating")
    : showingTranslation
      ? t("showOriginal")
      : translated !== null
        ? t("showTranslation")
        : t("translateReview");

  return (
    <li className="border-b border-hairline py-6">
      <div className="flex items-center gap-3">
        <span className="flex size-9 shrink-0 items-center justify-center rounded-full bg-surface-soft font-mono text-xs text-ink">
          {initials}
        </span>
        <div className="min-w-0">
          <p className="text-sm font-semibold text-ink">{review.authorName}</p>
          <p className="font-mono text-[11px] uppercase tracking-wider text-ink-muted">
            {[review.country, review.date].filter(Boolean).join(" · ")}
          </p>
        </div>
        <StarRating
          value={review.rating}
          size="size-3.5"
          className="ml-auto shrink-0"
        />
      </div>
      <p className="mt-3 max-w-prose text-sm text-ink-body">{body}</p>
      {foreign && (
        <p className="mt-2 flex flex-wrap items-center gap-x-2 gap-y-1 text-xs">
          <button
            type="button"
            onClick={onToggle}
            disabled={loading}
            className="font-medium text-ink underline underline-offset-4 disabled:opacity-50"
          >
            {label}
          </button>
          {showingTranslation && (
            <span className="text-ink-muted-soft">
              {t("translatedFrom", { lang: langName })}
            </span>
          )}
        </p>
      )}
    </li>
  );
}

function displayLanguage(code: string | undefined, locale: string): string {
  if (!code) return "";
  try {
    return (
      new Intl.DisplayNames([locale], { type: "language" }).of(code) ?? code
    );
  } catch {
    return code;
  }
}
