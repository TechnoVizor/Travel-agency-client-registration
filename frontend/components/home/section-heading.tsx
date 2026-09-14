import { Link } from "@/lib/i18n/navigation";
import { TextReveal } from "@/components/ui/text-reveal";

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
    <div className="mb-6 flex items-baseline justify-between">
      <h2 className="text-2xl font-bold tracking-tight text-ink">
        <TextReveal text={title} />
      </h2>
      {seeAllHref && (
        <Link
          href={seeAllHref}
          className="text-sm font-medium text-ink underline-offset-4 hover:underline"
        >
          {seeAllLabel}
        </Link>
      )}
    </div>
  );
}
