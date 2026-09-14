import { Link } from "@/lib/i18n/navigation";
import { getTranslations } from "next-intl/server";
import { NearbyMap } from "@/components/home/nearby-map";
import { TextReveal } from "@/components/ui/text-reveal";
import { formatPrice } from "@/lib/format";
import type { Tour } from "@/lib/types";

export async function NearbySection({ shortTrips }: { shortTrips: Tour[] }) {
  const t = await getTranslations("home");
  return (
    <section className="mt-16 overflow-hidden bg-surface-soft py-16 lg:py-20">
      <div className="mx-auto max-w-xl px-5 text-center md:px-10">
        <p className="mb-3 font-mono text-xs uppercase tracking-wider text-ink-muted">
          {t("weekendTrips")}
        </p>
        <h2 className="text-2xl font-bold tracking-tight text-ink md:text-3xl">
          <TextReveal text={t("shortTripsTitle")} />
        </h2>
        <p className="mt-2 text-ink-muted">{t("shortTripsSubtitle")}</p>
      </div>

      {/* Full-bleed map, edges dissolved into the band. Plain gradient
          overlays rather than a `mask-image` on the whole element — a mask
          keeps the map on its own layer and re-composites it every scroll
          frame as it passes through the viewport. */}
      <div className="relative mt-10">
        <NearbyMap />
        <div
          aria-hidden
          className="pointer-events-none absolute inset-x-0 top-0 h-14 bg-gradient-to-b from-surface-soft to-transparent"
        />
        <div
          aria-hidden
          className="pointer-events-none absolute inset-x-0 bottom-0 h-14 bg-gradient-to-t from-surface-soft to-transparent"
        />
      </div>

      <div className="mx-auto mt-10 flex max-w-3xl flex-col items-stretch divide-y divide-hairline px-5 sm:flex-row sm:divide-x sm:divide-y-0 md:px-10">
        {shortTrips.map((tour) => (
          <Link
            key={tour.id}
            href={`/tours/${tour.slug}`}
            className="group flex flex-1 flex-col items-center gap-0.5 py-4 text-center sm:px-5"
          >
            <span className="bg-[linear-gradient(currentColor,currentColor)] bg-[length:0%_1px] bg-left-bottom bg-no-repeat pb-px text-sm font-medium text-ink transition-[background-size] duration-300 ease-out group-hover:bg-[length:100%_1px]">
              {tour.title}
            </span>
            <span className="font-mono text-xs tracking-wide text-ink-muted">
              {tour.durationDays}d · {formatPrice(tour.priceCents, tour.currency)}
            </span>
          </Link>
        ))}
      </div>
    </section>
  );
}
