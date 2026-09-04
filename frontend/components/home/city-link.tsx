import Link from "next/link";

export function CityLink({ city, detail }: { city: string; detail: string }) {
  return (
    <Link href="/destinations" className="block py-2">
      <div className="text-base font-semibold text-ink">{city}</div>
      <div className="text-sm text-ink-muted">{detail}</div>
    </Link>
  );
}
