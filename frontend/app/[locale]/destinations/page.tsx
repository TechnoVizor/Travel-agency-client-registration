import type { Metadata } from "next";
import { Link } from "@/i18n/navigation";
import { X } from "lucide-react";
import { getTranslations } from "next-intl/server";
import { CategoryStrip } from "@/components/home/category-strip";
import { DestinationsFilters } from "@/components/home/destinations-filters";
import { DestinationsSearch } from "@/components/home/destinations-search";
import { DestinationsSort } from "@/components/home/destinations-sort";
import { TourCard } from "@/components/home/tour-card";
import { CityLink } from "@/components/home/city-link";
import { Reveal } from "@/components/ui/reveal";
import { TextReveal } from "@/components/ui/text-reveal";
import { getTours } from "@/lib/catalog";
import {
  clampRange,
  dayBoundsOf,
  destinationsHref,
  priceBoundsOf,
  type TourFilterParams,
} from "@/lib/destinations-filters";
import { pageMeta } from "@/lib/seo";
import { PREFERENCE_OPTIONS, type DestinationCity } from "@/lib/types";

export async function generateMetadata(): Promise<Metadata> {
  const t = await getTranslations("seo");
  const m = t.raw("destinations") as { title: string; description: string };
  return pageMeta({ ...m, path: "/destinations" });
}

export default async function DestinationsPage({
  searchParams,
}: {
  searchParams: Promise<TourFilterParams>;
}) {
  const params = await searchParams;
  const { where, category, sort, priceMin, priceMax, daysMin, daysMax } = params;
  const [t, allTours] = await Promise.all([
    getTranslations("destinations"),
    getTours(sort),
  ]);
  const cities = t.raw("cities") as DestinationCity[];
  const categoryLabels = t.raw("categories") as string[];
  const categoryLabel = (id: string) =>
    categoryLabels[PREFERENCE_OPTIONS.findIndex((o) => o.id === id)] ?? id;

  // Price + duration sliders (#26/#27) span the real catalogue range and
  // filter client-side here, same as `where`/`category` — only `sort` is an
  // API param. Bounds come from the fetched set so they stay honest.
  const priceBounds = priceBoundsOf(allTours.map((tour) => tour.priceCents));
  const dayBounds = dayBoundsOf(allTours.map((tour) => tour.durationDays));
  const [priceLo, priceHi] = clampRange(priceMin, priceMax, priceBounds);
  const [dayLo, dayHi] = clampRange(daysMin, daysMax, dayBounds);

  const q = where?.trim().toLowerCase();
  const tours = allTours.filter((tour) => {
    if (q && !(tour.title.toLowerCase().includes(q) || tour.country.toLowerCase().includes(q))) {
      return false;
    }
    if (category && tour.category !== category) return false;
    const dollars = tour.priceCents / 100;
    if (dollars < priceLo || dollars > priceHi) return false;
    if (tour.durationDays < dayLo || tour.durationDays > dayHi) return false;
    return true;
  });

  // "filteredCount"/"noMatch" read as "... in {where}" - reuse that slot for
  // whichever filter is active (or both, joined) rather than adding new
  // locale strings for a category-only or combined filter.
  const activeLabel = [category && categoryLabel(category), where]
    .filter(Boolean)
    .join(" · ");

  // Remount the filter sliders when the range params change from outside
  // (Clear all, category switch, browser back) so their local drag state
  // re-seeds from the URL.
  const filtersKey = [priceMin, priceMax, daysMin, daysMax].join("|");

  return (
    <div className="px-5 pt-14 pb-16 md:px-10 lg:px-20">
      <p className="mb-3 font-mono text-xs uppercase tracking-wider text-ink-muted">
        {activeLabel
          ? t("filteredCount", { count: tours.length, where: activeLabel })
          : t("subtitle", { count: tours.length })}
      </p>
      <h1 className="tracking-display max-w-3xl text-4xl font-bold text-balance text-ink md:text-5xl">
        <TextReveal text={t("heading")} />
      </h1>

      {(where || category) && (
        <div className="mt-5 flex flex-wrap gap-2">
          {where && (
            <Link
              href={destinationsHref({ ...params, where: undefined })}
              aria-label={t("clearFilter")}
              className="inline-flex items-center gap-2 rounded-full border border-ink bg-ink px-3.5 py-1.5 text-sm text-canvas transition-colors hover:bg-rausch hover:border-rausch"
            >
              {where}
              <X className="size-3.5" />
            </Link>
          )}
          {category && (
            <Link
              href={destinationsHref({ ...params, category: undefined })}
              aria-label={t("clearFilter")}
              className="inline-flex items-center gap-2 rounded-full border border-ink bg-ink px-3.5 py-1.5 text-sm text-canvas transition-colors hover:bg-rausch hover:border-rausch"
            >
              {categoryLabel(category)}
              <X className="size-3.5" />
            </Link>
          )}
        </div>
      )}

      <hr className="my-10 border-hairline" />

      <div className="flex items-center gap-4">
        <div className="min-w-0 flex-1">
          <CategoryStrip
            active={category}
            hrefFor={(id) => destinationsHref({ ...params, category: id })}
          />
        </div>
        <DestinationsSort params={params} className="hidden shrink-0 sm:flex" />
        <DestinationsSearch params={params} className="hidden shrink-0 sm:flex" />
      </div>

      <div className="mt-10 lg:grid lg:grid-cols-[13rem_1fr] lg:gap-12">
        <DestinationsFilters
          key={filtersKey}
          params={params}
          priceBounds={priceBounds}
          dayBounds={dayBounds}
          className="mb-10 lg:mb-0"
        />

        <div className="min-w-0">
          {tours.length > 0 ? (
            <div className="grid grid-cols-2 gap-x-4 gap-y-10 sm:grid-cols-3 lg:grid-cols-4 xl:grid-cols-5">
              {tours.map((tour) => (
                <TourCard key={tour.id} tour={tour} />
              ))}
            </div>
          ) : (
            <p className="text-ink-muted">
              {t("noMatch", { where: activeLabel })}{" "}
              <Link
                href="/destinations"
                className="text-ink underline underline-offset-4"
              >
                {t("seeAll")}
              </Link>
            </p>
          )}
        </div>
      </div>

      <hr className="mt-16 border-hairline" />
      <Reveal className="pt-12">
        <h2 className="mb-8 text-2xl font-bold tracking-tight text-ink md:text-3xl">
          <TextReveal text={t("browseByDestination")} />
        </h2>
        <div className="grid grid-cols-2 gap-x-10 gap-y-2 sm:grid-cols-3">
          {cities.map((destination) => (
            <CityLink
              key={destination.city}
              city={destination.city}
              detail={destination.detail}
            />
          ))}
        </div>
      </Reveal>
    </div>
  );
}
