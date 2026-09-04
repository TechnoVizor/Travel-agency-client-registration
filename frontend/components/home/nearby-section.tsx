import Link from "next/link";
import { NearbyMap } from "@/components/home/nearby-map";
import { formatPrice } from "@/lib/catalog";
import type { Tour } from "@/lib/types";

export function NearbySection({ shortTrips }: { shortTrips: Tour[] }) {
  return (
    <section className="mt-16 bg-surface-soft">
      <div className="px-5 py-16 md:px-10 lg:px-20 lg:py-20">
        <div className="mx-auto max-w-xl text-center">
          <h2 className="mb-2 text-2xl font-bold tracking-tight text-ink md:text-3xl">
            Short trips near you
          </h2>
          <p className="text-ink-muted">
            Weekend-length getaways you can book on short notice. See
            what&apos;s close by.
          </p>
        </div>

        <div className="mt-8">
          <NearbyMap />
        </div>

        <div className="mx-auto mt-8 grid max-w-4xl gap-2 sm:grid-cols-3">
          {shortTrips.map((tour) => (
            <Link
              key={tour.id}
              href={`/tours/${tour.slug}`}
              className="flex items-center justify-between rounded-xl border border-hairline bg-white px-4 py-3 text-sm transition-colors hover:border-rausch/40"
            >
              <span className="font-medium text-ink">{tour.title}</span>
              <span className="text-ink-muted">
                {tour.durationDays}d · {formatPrice(tour.priceCents)}
              </span>
            </Link>
          ))}
        </div>
      </div>
    </section>
  );
}
