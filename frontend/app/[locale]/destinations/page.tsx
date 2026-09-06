import type { Metadata } from "next";
import Link from "next/link";
import { X } from "lucide-react";
import { getTranslations } from "next-intl/server";
import { CategoryStrip } from "@/components/home/category-strip";
import { TourCard } from "@/components/home/tour-card";
import { CityLink } from "@/components/home/city-link";
import { Reveal } from "@/components/ui/reveal";
import { TextReveal } from "@/components/ui/text-reveal";
import { getTours } from "@/lib/catalog";
import { pageMeta } from "@/lib/seo";
import type { DestinationCity } from "@/lib/types";

export async function generateMetadata(): Promise<Metadata> {
  const t = await getTranslations("seo");
  const m = t.raw("destinations") as { title: string; description: string };
  return pageMeta({ ...m, path: "/destinations" });
}

export default async function DestinationsPage({
  searchParams,
}: {
  searchParams: Promise<{ where?: string }>;
}) {
  const { where } = await searchParams;
  const [t, allTours] = await Promise.all([
    getTranslations("destinations"),
    getTours(),
  ]);
  const cities = t.raw("cities") as DestinationCity[];

  const q = where?.trim().toLowerCase();
  const tours = q
    ? allTours.filter(
        (tour) =>
          tour.title.toLowerCase().includes(q) ||
          tour.country.toLowerCase().includes(q),
      )
    : allTours;

  return (
    <div className="px-5 pt-14 pb-16 md:px-10 lg:px-20">
      <p className="mb-3 font-mono text-xs uppercase tracking-wider text-ink-muted">
        {where
          ? t("filteredCount", { count: tours.length, where })
          : t("subtitle", { count: tours.length })}
      </p>
      <h1 className="tracking-display max-w-3xl text-4xl font-bold text-balance text-ink md:text-5xl">
        <TextReveal text={t("heading")} />
      </h1>

      {where && (
        <Link
          href="/destinations"
          aria-label={t("clearFilter")}
          className="mt-5 inline-flex items-center gap-2 rounded-full border border-ink bg-ink px-3.5 py-1.5 text-sm text-white transition-colors hover:bg-rausch hover:border-rausch"
        >
          {where}
          <X className="size-3.5" />
        </Link>
      )}

      <hr className="my-10 border-hairline" />

      <CategoryStrip />

      {tours.length > 0 ? (
        <div className="mt-10 grid grid-cols-2 gap-x-4 gap-y-10 sm:grid-cols-3 lg:grid-cols-6">
          {tours.map((tour) => (
            <TourCard key={tour.id} tour={tour} />
          ))}
        </div>
      ) : (
        <p className="mt-10 text-ink-muted">
          {t("noMatch", { where: where ?? "" })}{" "}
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
