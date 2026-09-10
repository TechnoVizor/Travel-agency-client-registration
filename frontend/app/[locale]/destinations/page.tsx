import type { Metadata } from "next";
import { Link } from "@/i18n/navigation";
import { X } from "lucide-react";
import { getTranslations } from "next-intl/server";
import { CategoryStrip } from "@/components/home/category-strip";
import { DestinationsSearch } from "@/components/home/destinations-search";
import { DestinationsSort } from "@/components/home/destinations-sort";
import { TourCard } from "@/components/home/tour-card";
import { CityLink } from "@/components/home/city-link";
import { Reveal } from "@/components/ui/reveal";
import { TextReveal } from "@/components/ui/text-reveal";
import { getTours } from "@/lib/catalog";
import { pageMeta } from "@/lib/seo";
import { PREFERENCE_OPTIONS, type DestinationCity } from "@/lib/types";

function destinationsHref(params: { where?: string; category?: string; sort?: string }) {
  const sp = new URLSearchParams();
  if (params.where) sp.set("where", params.where);
  if (params.category) sp.set("category", params.category);
  if (params.sort) sp.set("sort", params.sort);
  const qs = sp.toString();
  return qs ? `/destinations?${qs}` : "/destinations";
}

export async function generateMetadata(): Promise<Metadata> {
  const t = await getTranslations("seo");
  const m = t.raw("destinations") as { title: string; description: string };
  return pageMeta({ ...m, path: "/destinations" });
}

export default async function DestinationsPage({
  searchParams,
}: {
  searchParams: Promise<{ where?: string; category?: string; sort?: string }>;
}) {
  const { where, category, sort } = await searchParams;
  const [t, allTours] = await Promise.all([
    getTranslations("destinations"),
    getTours(sort),
  ]);
  const cities = t.raw("cities") as DestinationCity[];
  const categoryLabels = t.raw("categories") as string[];
  const categoryLabel = (id: string) =>
    categoryLabels[PREFERENCE_OPTIONS.findIndex((o) => o.id === id)] ?? id;

  const q = where?.trim().toLowerCase();
  const tours = allTours.filter((tour) => {
    if (q && !(tour.title.toLowerCase().includes(q) || tour.country.toLowerCase().includes(q))) {
      return false;
    }
    if (category && tour.category !== category) return false;
    return true;
  });

  // "filteredCount"/"noMatch" read as "... in {where}" - reuse that slot for
  // whichever filter is active (or both, joined) rather than adding new
  // locale strings for a category-only or combined filter.
  const activeLabel = [category && categoryLabel(category), where]
    .filter(Boolean)
    .join(" · ");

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
              href={destinationsHref({ category, sort })}
              aria-label={t("clearFilter")}
              className="inline-flex items-center gap-2 rounded-full border border-ink bg-ink px-3.5 py-1.5 text-sm text-white transition-colors hover:bg-rausch hover:border-rausch"
            >
              {where}
              <X className="size-3.5" />
            </Link>
          )}
          {category && (
            <Link
              href={destinationsHref({ where, sort })}
              aria-label={t("clearFilter")}
              className="inline-flex items-center gap-2 rounded-full border border-ink bg-ink px-3.5 py-1.5 text-sm text-white transition-colors hover:bg-rausch hover:border-rausch"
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
            hrefFor={(id) => destinationsHref({ where, category: id, sort })}
          />
        </div>
        <DestinationsSort where={where} category={category} sort={sort} className="hidden shrink-0 sm:flex" />
        <DestinationsSearch where={where} category={category} className="hidden shrink-0 sm:flex" />
      </div>

      {tours.length > 0 ? (
        <div className="mt-10 grid grid-cols-2 gap-x-4 gap-y-10 sm:grid-cols-3 lg:grid-cols-6">
          {tours.map((tour) => (
            <TourCard key={tour.id} tour={tour} />
          ))}
        </div>
      ) : (
        <p className="mt-10 text-ink-muted">
          {t("noMatch", { where: activeLabel })}{" "}
          <Link
            href="/destinations"
            className="text-ink underline underline-offset-4"
          >
            {t("seeAll")}
          </Link>
        </p>
      )}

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
