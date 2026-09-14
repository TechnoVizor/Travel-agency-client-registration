import { Link } from "@/lib/i18n/navigation";
import { CountUp } from "@/components/ui/count-up";
import { CityPreview } from "@/components/home/city-preview";

export function CityLink({ city, detail }: { city: string; detail: string }) {
  return (
    <CityPreview city={city}>
      <Link
        href={`/destinations?where=${encodeURIComponent(city)}`}
        className="group flex flex-col gap-1 py-3 transition-transform duration-300 ease-out hover:-translate-y-0.5"
      >
        <span className="relative inline-block self-start text-2xl font-bold tracking-tight text-ink md:text-3xl">
          {city}
          <span
            aria-hidden
            className="absolute -bottom-0.5 left-0 h-px w-full origin-left scale-x-0 bg-ink transition-transform duration-300 ease-out group-hover:scale-x-100"
          />
        </span>
        <span className="text-xs font-medium uppercase tracking-wider text-ink-muted">
          <CountUp value={detail} />
        </span>
      </Link>
    </CityPreview>
  );
}
