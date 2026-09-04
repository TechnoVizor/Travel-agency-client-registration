import Link from "next/link";
import { notFound } from "next/navigation";
import { ArrowLeft, Star } from "lucide-react";
import { PhotoPlate } from "@/components/photo-plate";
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
    <div className="px-5 py-12 md:px-10 lg:px-20">
      <Link
        href="/destinations"
        className="mb-6 inline-flex items-center gap-1.5 text-sm text-ink"
      >
        <ArrowLeft className="size-4" />
        Back to destinations
      </Link>

      <PhotoPlate
        src={tour.photoUrl}
        alt={tour.title}
        ratio="16 / 6"
        sizes="100vw"
        priority
      />

      <div className="mt-8 grid gap-8 lg:grid-cols-[1fr_340px]">
        <div>
          <h1 className="mb-1 text-3xl font-bold tracking-tight text-ink">
            {tour.title}
          </h1>
          <p className="mb-3 text-ink-muted">
            {tour.country} · {tour.durationDays} days · {tour.groupType}
          </p>
          <span className="inline-flex items-center gap-1 text-ink">
            <Star className="size-3.5 fill-ink text-ink" />
            {tour.rating.toFixed(2)}
          </span>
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
  );
}
