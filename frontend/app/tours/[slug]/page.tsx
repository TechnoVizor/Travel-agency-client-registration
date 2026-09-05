import Link from "next/link";
import { notFound } from "next/navigation";
import { ArrowLeft, Star } from "lucide-react";
import { ArticleHero } from "@/components/ui/article-hero";
import { buttonVariants } from "@/components/ui/button";
import { getTour, formatPrice } from "@/lib/catalog";
import { cn } from "@/lib/utils";

export default async function TourDetailPage({
  params,
}: {
  params: Promise<{ slug: string }>;
}) {
  const { slug } = await params;
  const tour = await getTour(slug);
  if (!tour) notFound();

  return (
    <>
      <div className="mx-auto max-w-[1100px] px-5 pt-8 md:px-10">
        <Link
          href="/destinations"
          className="inline-flex items-center gap-1.5 text-sm text-ink"
        >
          <ArrowLeft className="size-4" />
          Back to destinations
        </Link>
      </div>

      <ArticleHero
        photo={tour.photoUrl}
        title={tour.title}
        kicker={`${tour.country} · ${tour.durationDays} days`}
      />

      <div className="mx-auto max-w-[1100px] px-5 py-12 md:px-10">
        <div className="grid gap-8 lg:grid-cols-[1fr_340px]">
          <div className="space-y-3">
            <span className="inline-flex items-center gap-1 text-ink">
              <Star className="size-3.5 fill-ink text-ink" />
              {tour.rating.toFixed(2)}
            </span>
            <p className="text-ink-muted">{tour.groupType}</p>
            <p className="max-w-prose text-ink-body">
              Small groups, local guides, and a route our team has walked
              themselves — no packed buses, no commission-driven detours.
            </p>
          </div>

          <div className="h-fit rounded-lg border border-hairline p-6 shadow-float">
            <div className="mb-4 text-2xl font-bold text-ink">
              {formatPrice(tour.priceCents)}{" "}
              <span className="text-base font-normal text-ink-muted">person</span>
            </div>
            <Link
              href={`/register?tour=${tour.slug}`}
              className={cn(buttonVariants({ size: "cta" }), "w-full")}
            >
              Reserve
            </Link>
            <p className="mt-3 text-center text-sm text-ink-muted">
              You won&apos;t be charged yet
            </p>
          </div>
        </div>
      </div>
    </>
  );
}
