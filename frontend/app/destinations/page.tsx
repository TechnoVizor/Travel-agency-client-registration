import type { Metadata } from "next";
import { CategoryStrip } from "@/components/home/category-strip";
import { TourCard } from "@/components/home/tour-card";
import { CityLink } from "@/components/home/city-link";
import { Reveal } from "@/components/ui/reveal";
import { TextReveal } from "@/components/ui/text-reveal";
import { getTours } from "@/lib/catalog";
import { DESTINATIONS } from "@/lib/seed-data";

export const metadata: Metadata = { title: "Destinations" };

export default async function DestinationsPage() {
  const tours = await getTours();

  return (
    <div className="px-5 pt-14 pb-16 md:px-10 lg:px-20">
      <p className="mb-3 font-mono text-xs uppercase tracking-wider text-ink-muted">
        {tours.length} small-group trips · 6 continents
      </p>
      <h1 className="tracking-display max-w-3xl text-4xl font-bold text-balance text-ink md:text-5xl">
        <TextReveal text="Tours & destinations" />
      </h1>

      <hr className="my-10 border-hairline" />

      <CategoryStrip />

      <div className="mt-10 grid grid-cols-2 gap-x-4 gap-y-10 sm:grid-cols-3 lg:grid-cols-6">
        {tours.map((tour) => (
          <TourCard key={tour.id} tour={tour} />
        ))}
      </div>

      <hr className="mt-16 border-hairline" />
      <Reveal className="pt-12">
        <h2 className="mb-8 text-2xl font-bold tracking-tight text-ink md:text-3xl">
          <TextReveal text="Browse by destination" />
        </h2>
        <div className="grid grid-cols-2 gap-x-10 gap-y-2 sm:grid-cols-3">
          {DESTINATIONS.map((destination) => (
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
