import { Link } from "@/lib/i18n/navigation";
import { CityPreview } from "@/components/home/city-preview";

type Destination = { city: string; detail: string };

/**
 * Typographic destination index: a horizontal, snap-scrolling row of
 * oversized city names with a monospace counter and a small meta label.
 * No auto-marquee, no icons, the type carries it. An edge-fade mask keeps
 * the scroll boundaries soft.
 */
export function DestinationCarousel({
  destinations,
}: {
  destinations: Destination[];
}) {
  return (
    <div className="relative overflow-hidden [mask-image:linear-gradient(to_right,transparent,black_4%,black_96%,transparent)]">
      <div className="no-scrollbar flex snap-x snap-mandatory items-start gap-12 overflow-x-auto scroll-smooth px-5 py-4 md:gap-20 md:px-10 lg:px-20">
        {destinations.map((d, i) => (
          <CityPreview key={d.city} city={d.city}>
            <Link
              href={`/destinations?where=${encodeURIComponent(d.city)}`}
              className="group flex shrink-0 snap-start flex-col gap-3 transition-transform duration-300 ease-out hover:-translate-y-1"
            >
              <span className="font-mono text-xs tabular-nums text-ink-muted-soft">
                {String(i + 1).padStart(2, "0")}
              </span>
              <span className="relative inline-block text-3xl font-bold tracking-display text-ink md:text-5xl">
                {d.city}
                <span
                  aria-hidden
                  className="absolute -bottom-1 left-0 h-px w-full origin-left scale-x-0 bg-ink transition-transform duration-300 ease-out group-hover:scale-x-100"
                />
              </span>
              <span className="text-xs font-medium uppercase tracking-wider text-ink-muted">
                {d.detail}
              </span>
            </Link>
          </CityPreview>
        ))}
      </div>
    </div>
  );
}
