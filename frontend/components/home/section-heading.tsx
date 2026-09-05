import Link from "next/link";

type SectionHeadingProps = {
  title: string;
  seeAllHref?: string;
  seeAllLabel?: string;
};

export function SectionHeading({
  title,
  seeAllHref,
  seeAllLabel = "See all",
}: SectionHeadingProps) {
  return (
    <div className="reveal-up mb-6 flex items-baseline justify-between">
      <h2 className="text-2xl font-bold tracking-tight text-ink">{title}</h2>
      {seeAllHref && (
        <Link
          href={seeAllHref}
          className="text-sm font-medium text-ink hover:text-rausch"
        >
          {seeAllLabel}
        </Link>
      )}
    </div>
  );
}
