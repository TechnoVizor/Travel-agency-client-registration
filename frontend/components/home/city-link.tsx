import Link from "next/link";
import { CountUp } from "@/components/ui/count-up";

export function CityLink({ city, detail }: { city: string; detail: string }) {
  return (
    <Link href="/destinations" className="reveal-up block py-2">
      <div className="text-base font-semibold text-ink">{city}</div>
      <div className="text-sm text-ink-muted">
        <CountUp value={detail} />
      </div>
    </Link>
  );
}
