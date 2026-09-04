import type { Metadata } from "next";
import { CategoryStrip } from "@/components/home/category-strip";
import { TourCard } from "@/components/home/tour-card";
import { CityLink } from "@/components/home/city-link";
import { Reveal } from "@/components/ui/reveal";
import { getTours } from "@/lib/catalog";
import { DESTINATIONS } from "@/lib/seed-data";

export const metadata: Metadata = { title: "Destinations" };

export default async function DestinationsPage() {
  const tours = await getTours();

  return (
    <div className="px-5 py-12 md:px-10 lg:px-20">
      <h1 className="text-3xl font-bold tracking-tight text-ink">
        Tours &amp; destinations
      </h1>
      <p className="mt-1 mb-8 text-ink-muted">
        {tours.length} small-group trips across 6 continents.
      </p>

      <CategoryStrip />

      <div className="mt-8 grid grid-cols-2 gap-x-4 gap-y-8 sm:grid-cols-3 lg:grid-cols-6">
        {tours.map((tour) => (
          <TourCard key={tour.id} tour={tour} />
        ))}
      </div>

      <Reveal>
        <h2 className="mt-16 mb-6 text-2xl font-bold tracking-tight text-ink">
          Browse by destination
        </h2>
        <div className="grid grid-cols-2 gap-x-8 gap-y-2 sm:grid-cols-3">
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
