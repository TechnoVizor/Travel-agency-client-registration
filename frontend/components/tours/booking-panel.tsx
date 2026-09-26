import { ArrowUpRight } from "lucide-react";
import { useTranslations } from "next-intl";
import { buttonVariants } from "@/components/ui/button";
import { formatPrice } from "@/lib/format";
import { cn } from "@/lib/utils";

/**
 * The tour page's price rail. Farhaven sells nothing and takes no payment: the
 * only action is a link out to the tour's Viator page, where the booking and
 * the contract happen. `sponsored` because Viator's url carries our affiliate ids.
 */
export function BookingPanel({
  priceCents,
  currency,
  durationDays,
  groupType,
  bookingUrl,
}: {
  priceCents: number;
  currency?: string;
  durationDays: number;
  groupType: string;
  bookingUrl?: string;
}) {
  const t = useTranslations("tour");
  return (
    <div className="rounded-lg border border-hairline p-6 shadow-float">
      <div className="flex items-baseline gap-1.5">
        <span className="text-sm text-ink-muted">{t("priceFrom")}</span>
        <span className="text-2xl font-bold text-ink">
          {formatPrice(priceCents, currency)}
        </span>
        <span className="text-sm text-ink-muted">{t("perPerson")}</span>
      </div>

      {bookingUrl ? (
        <a
          href={bookingUrl}
          target="_blank"
          rel="noopener noreferrer sponsored"
          className={cn(buttonVariants({ size: "cta" }), "mt-4 w-full")}
        >
          {t("bookOnViator")}
          <ArrowUpRight />
        </a>
      ) : (
        <p className="mt-4 text-sm text-ink-muted">{t("bookingUnavailable")}</p>
      )}

      <p className="mt-3 text-center text-sm text-ink-muted">{t("viatorNotice")}</p>
      <ul className="mt-5 grid gap-2 border-t border-hairline pt-5 font-mono text-xs text-ink-muted">
        <li>{t("priceNote")}</li>
        <li>
          {t("daysCount", { count: durationDays })} · {groupType}
        </li>
      </ul>
    </div>
  );
}
