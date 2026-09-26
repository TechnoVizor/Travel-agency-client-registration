import type { Metadata } from "next";
import { getTranslations } from "next-intl/server";
import type { DestinationCity } from "@/lib/types";
import { pageMeta } from "@/lib/seo";
import { Hero } from "@/components/home/hero";
import { CategoryStrip } from "@/components/home/category-strip";
import { SectionHeading } from "@/components/home/section-heading";
import { TourCarousel } from "@/components/home/tour-carousel";
import { JournalCard } from "@/components/home/journal-card";
import { DestinationCarousel } from "@/components/home/destination-carousel";
import { NearbySection } from "@/components/home/nearby-section";
import { WhyStrip } from "@/components/home/why-strip";
import { TrustMetrics } from "@/components/home/trust-metrics";
import { CtaBand } from "@/components/home/cta-band";
import { Reveal } from "@/components/ui/reveal";
import { getTours, getJournal } from "@/lib/catalog";

export async function generateMetadata(): Promise<Metadata> {
  const t = await getTranslations("seo");
  const m = t.raw("home") as { title: string; description: string };
  return pageMeta({ ...m, path: "/", absoluteTitle: true });
}

export default async function Home() {
  const [t, td, tours, journal] = await Promise.all([
    getTranslations("home"),
    getTranslations("destinations"),
    getTours(),
    getJournal(),
  ]);
  const cities = td.raw("cities") as DestinationCity[];
  const shortTrips = [...tours]
    .sort((a, b) => a.durationDays - b.durationDays)
    .slice(0, 3);
  // TourCarousel renders every tour it's handed into the DOM; the home page
  // only needs a short "popular" strip, not all ~170. "See all" -> /destinations.
  const popularTours = [...tours].sort((a, b) => b.rating - a.rating).slice(0, 15);

  return (
    <>
      <Hero />

      <div className="px-5 md:px-10 lg:px-20">
        <section className="pt-10">
          <CategoryStrip hrefFor={(id) => (id ? `/destinations?category=${id}` : "/destinations")} />
        </section>

        <hr className="mt-12 border-hairline" />
        <Reveal className="pt-12">
          <section>
            <TourCarousel tours={popularTours} title={t("popularTours")} seeAllHref="/destinations" seeAllLabel={t("seeAll")} />
          </section>
        </Reveal>


        <hr className="mt-12 border-hairline" />
        <Reveal className="pt-12">
          <section>
            <SectionHeading title={t("popularDestinations")} seeAllHref="/destinations" seeAllLabel={t("seeAll")} />
          </section>
        </Reveal>
      </div>

      <div className="mt-8 mb-4">
        <DestinationCarousel destinations={cities} />
      </div>

      <div className="px-5 md:px-10 lg:px-20">
        <hr className="mt-12 border-hairline" />
        <Reveal className="pb-4 pt-12">
          <section>
            <SectionHeading title={t("fromTheJournal")} seeAllHref="/journal" seeAllLabel={t("seeAll")} />
            <div className="grid grid-cols-1 gap-x-4 gap-y-8 sm:grid-cols-3">
              {journal.map((post, i) => (
                <JournalCard key={post.id} post={post} index={i} />
              ))}
            </div>
          </section>
        </Reveal>
      </div>

      <NearbySection shortTrips={shortTrips} />

      <div className="mt-16">
        <WhyStrip />
      </div>

      <div className="mt-16">
        <TrustMetrics />
      </div>

      <CtaBand />
    </>
  );
}
