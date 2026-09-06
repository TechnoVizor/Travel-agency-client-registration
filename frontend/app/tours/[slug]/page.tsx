import Link from "next/link";
import { notFound } from "next/navigation";
import { ArrowLeft, ArrowUpRight, Check, Star, X } from "lucide-react";
import { ArticleHero } from "@/components/ui/article-hero";
import { Reveal } from "@/components/ui/reveal";
import { TextReveal } from "@/components/ui/text-reveal";
import { buttonVariants } from "@/components/ui/button";
import { TourMap } from "@/components/tours/tour-map";
import { getTour, formatPrice } from "@/lib/catalog";
import {
  getTourContent,
  mapsLink,
  reviewStats,
  tourCoords,
} from "@/lib/tour-content";
import { cn } from "@/lib/utils";

const ITINERARY_PREVIEW = 4;

export default async function TourDetailPage({
  params,
}: {
  params: Promise<{ slug: string }>;
}) {
  const { slug } = await params;
  const tour = await getTour(slug);
  if (!tour) notFound();

  const content = getTourContent(tour);
  const stats = reviewStats(tour);
  const coords = tourCoords(slug);

  const gettingThere: [string, string][] = [
    ["Meeting point", content.meetingPoint.address],
    ["Directions", content.meetingPoint.directions],
    ["Getting around", content.meetingPoint.transit],
  ];

  const facts = [
    { label: "Duration", value: `${tour.durationDays} days` },
    { label: "Group", value: tour.groupType },
    { label: "Languages", value: "English" },
    { label: "Cancellation", value: "Free 48h" },
  ];

  const previewStops = content.itinerary.slice(0, ITINERARY_PREVIEW);
  const restStops = content.itinerary.slice(ITINERARY_PREVIEW);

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

      <div className="mx-auto max-w-[1100px] px-5 py-10 md:px-10">
        {/* Rating + quick facts bar */}
        <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
          <a
            href="#reviews"
            className="inline-flex items-center gap-1.5 text-sm text-ink"
          >
            <Star className="size-4 fill-ink text-ink" />
            <span className="font-semibold">{stats.average.toFixed(2)}</span>
            <span className="text-ink-muted">· {stats.total} reviews</span>
          </a>
          <dl className="flex flex-wrap divide-x divide-hairline">
            {facts.map((f) => (
              <div key={f.label} className="px-4 first:pl-0">
                <dt className="font-mono text-[11px] uppercase tracking-wider text-ink-muted">
                  {f.label}
                </dt>
                <dd className="text-sm text-ink">{f.value}</dd>
              </div>
            ))}
          </dl>
        </div>

        <div className="mt-10 grid gap-12 lg:grid-cols-[1fr_360px]">
          {/* Main column */}
          <div className="min-w-0">
            {/* Overview */}
            <section>
              <hr className="border-hairline" />
              <Reveal className="pt-10">
                <h2 className="text-2xl font-bold tracking-tight text-ink">
                  <TextReveal text="Overview" />
                </h2>
                <p className="mt-4 max-w-prose text-ink-body">{content.summary}</p>
                <ul className="mt-6 grid gap-2.5">
                  {content.highlights.map((h) => (
                    <li key={h} className="flex gap-3 text-ink-body">
                      <span
                        aria-hidden
                        className="mt-2 size-1.5 shrink-0 bg-ink"
                      />
                      {h}
                    </li>
                  ))}
                </ul>
              </Reveal>
            </section>

            {/* What's included */}
            <section>
              <hr className="mt-12 border-hairline" />
              <Reveal className="pt-10">
                <h2 className="text-2xl font-bold tracking-tight text-ink">
                  <TextReveal text="What's included" />
                </h2>
                <div className="mt-5 grid gap-x-10 gap-y-3 sm:grid-cols-2">
                  <ul className="grid gap-3">
                    {content.included.map((item) => (
                      <li key={item} className="flex gap-3 text-sm text-ink-body">
                        <Check className="mt-0.5 size-4 shrink-0 text-ink" strokeWidth={1.75} />
                        {item}
                      </li>
                    ))}
                  </ul>
                  <ul className="grid gap-3">
                    {content.excluded.map((item) => (
                      <li
                        key={item}
                        className="flex gap-3 text-sm text-ink-muted"
                      >
                        <X className="mt-0.5 size-4 shrink-0" strokeWidth={1.75} />
                        {item}
                      </li>
                    ))}
                  </ul>
                </div>
              </Reveal>
            </section>

            {/* Day by day */}
            <section>
              <hr className="mt-12 border-hairline" />
              <Reveal className="pt-10">
                <h2 className="text-2xl font-bold tracking-tight text-ink">
                  <TextReveal text="Day by day" />
                </h2>
                <ol className="mt-6 divide-y divide-hairline">
                  {previewStops.map((stop, i) => (
                    <ItineraryRow key={stop.title} index={i} stop={stop} />
                  ))}
                </ol>
                {restStops.length > 0 && (
                  <details className="group">
                    <summary className="mt-5 inline-flex cursor-pointer list-none items-center gap-1.5 text-sm font-medium text-ink underline-offset-4 hover:underline">
                      <span className="group-open:hidden">
                        Show {restStops.length} more {restStops.length === 1 ? "day" : "days"}
                      </span>
                      <span className="hidden group-open:inline">Show less</span>
                    </summary>
                    <ol className="divide-y divide-hairline border-t border-hairline">
                      {restStops.map((stop, i) => (
                        <ItineraryRow
                          key={stop.title}
                          index={i + ITINERARY_PREVIEW}
                          stop={stop}
                        />
                      ))}
                    </ol>
                  </details>
                )}
              </Reveal>
            </section>

            {/* Getting there */}
            <section>
              <hr className="mt-12 border-hairline" />
              <Reveal className="pt-10">
                <h2 className="text-2xl font-bold tracking-tight text-ink">
                  <TextReveal text="Getting there" />
                </h2>
                <dl className="mt-6 divide-y divide-hairline border-t border-hairline">
                  {gettingThere.map(([k, v]) => (
                    <div key={k} className="grid gap-1 py-3 sm:grid-cols-4">
                      <dt className="font-mono text-[11px] uppercase tracking-wider text-ink-muted">
                        {k}
                      </dt>
                      <dd className="text-sm text-ink-body sm:col-span-3">{v}</dd>
                    </div>
                  ))}
                </dl>

                <p className="mt-6 font-mono text-[11px] uppercase tracking-wider text-ink-muted">
                  What to bring
                </p>
                <ul className="mt-2 flex flex-wrap gap-2">
                  {content.whatToBring.map((item) => (
                    <li
                      key={item}
                      className="rounded-full border border-hairline px-3 py-1 text-xs text-ink-body"
                    >
                      {item}
                    </li>
                  ))}
                </ul>

                <div className="mt-6">
                  <TourMap coords={coords} label={tour.title} />
                  <a
                    href={mapsLink(coords, tour.title)}
                    target="_blank"
                    rel="noreferrer"
                    className="mt-3 inline-flex items-center gap-1 text-sm text-ink underline underline-offset-4"
                  >
                    Open in Google Maps
                    <ArrowUpRight className="size-3.5" />
                  </a>
                </div>
              </Reveal>
            </section>
          </div>

          {/* Booking rail */}
          <aside className="lg:sticky lg:top-24 lg:self-start">
            <div className="rounded-lg border border-hairline p-6 shadow-float">
              <div className="flex items-baseline gap-1.5">
                <span className="text-2xl font-bold text-ink">
                  {formatPrice(tour.priceCents)}
                </span>
                <span className="text-sm text-ink-muted">/ person</span>
              </div>
              <Link
                href={`/register?tour=${tour.slug}`}
                className={cn(buttonVariants({ size: "cta" }), "mt-4 w-full")}
              >
                Reserve
              </Link>
              <p className="mt-3 text-center text-sm text-ink-muted">
                You won&apos;t be charged yet
              </p>
              <ul className="mt-5 grid gap-2 border-t border-hairline pt-5 font-mono text-xs text-ink-muted">
                <li>Free cancellation up to 48h before</li>
                <li>Reserve now, pay later</li>
                <li>{tour.durationDays} days · {tour.groupType}</li>
              </ul>
            </div>
            <p className="mt-4 text-center text-sm text-ink-muted">
              Questions?{" "}
              <Link href="/contact" className="text-ink underline underline-offset-4">
                Contact us
              </Link>
            </p>
          </aside>
        </div>
      </div>
    </>
  );
}

function ItineraryRow({
  index,
  stop,
}: {
  index: number;
  stop: { title: string; text: string };
}) {
  return (
    <li className="grid grid-cols-[2rem_1fr] gap-x-5 py-7 sm:grid-cols-[3rem_1fr]">
      <span
        aria-hidden
        className="text-2xl font-light tabular-nums text-ink-muted-soft"
      >
        {String(index + 1).padStart(2, "0")}
      </span>
      <div>
        <h3 className="text-lg font-semibold tracking-tight text-ink">
          {stop.title}
        </h3>
        <p className="mt-2 max-w-prose text-ink-body">{stop.text}</p>
      </div>
    </li>
  );
}
