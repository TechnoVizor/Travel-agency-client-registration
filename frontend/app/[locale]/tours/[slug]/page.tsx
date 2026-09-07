import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";
import { ArrowLeft, ArrowUpRight, Check, Plus, Star, X } from "lucide-react";
import { Reveal } from "@/components/ui/reveal";
import { TextReveal } from "@/components/ui/text-reveal";
import { buttonVariants } from "@/components/ui/button";
import { TourCard } from "@/components/home/tour-card";
import { TourGallery } from "@/components/tours/tour-gallery";
import { TourMap } from "@/components/tours/tour-map";
import { ReviewForm } from "@/components/tours/review-form";
import { StarRating } from "@/components/tours/star-rating";
import { getTranslations } from "next-intl/server";
import { getTourDetail, getTourReviews, getTours, formatPrice } from "@/lib/catalog";
import { pageMeta, clampDescription, SITE_URL } from "@/lib/seo";
import { JsonLd } from "@/components/seo/json-ld";
import type { ItineraryStop, Review } from "@/lib/types";
import { cn } from "@/lib/utils";

const ITINERARY_PREVIEW = 4;
const FALLBACK_COORDS: [number, number] = [38.7223, -9.1393]; // Lisbon

export async function generateMetadata({
  params,
}: {
  params: Promise<{ slug: string }>;
}): Promise<Metadata> {
  const { slug } = await params;
  const tour = await getTourDetail(slug);
  if (!tour) return { title: "Tour not found" };
  return pageMeta({
    title: `${tour.title}, ${tour.country}`,
    description: clampDescription(tour.summary),
    path: `/tours/${slug}`,
    images: [tour.gallery[0] ?? tour.photoUrl],
  });
}

function mapsLink([lat, lng]: [number, number]) {
  return `https://www.google.com/maps/search/?api=1&query=${lat},${lng}`;
}

function reviewStats(reviews: Review[], fallbackAvg: number) {
  const total = reviews.length;
  const average =
    total > 0
      ? reviews.reduce((s, r) => s + r.rating, 0) / total
      : fallbackAvg;
  const distribution = [5, 4, 3, 2, 1].map((stars) => ({
    stars,
    // Ratings can be half-stars now, so bucket a 4.5 into the 5-row.
    count: reviews.filter((r) => Math.round(r.rating) === stars).length,
  }));
  return { total, average, distribution };
}

export default async function TourDetailPage({
  params,
}: {
  params: Promise<{ slug: string }>;
}) {
  const { slug } = await params;
  const [t, tour, reviews, allTours] = await Promise.all([
    getTranslations("tour"),
    getTourDetail(slug),
    getTourReviews(slug),
    getTours(),
  ]);
  if (!tour) notFound();

  const coords: [number, number] =
    tour.lat != null && tour.lng != null ? [tour.lat, tour.lng] : FALLBACK_COORDS;
  const stats = reviewStats(reviews, tour.rating);

  const related = [
    ...allTours.filter((t) => t.slug !== slug && t.country === tour.country),
    ...allTours.filter((t) => t.slug !== slug && t.country !== tour.country),
  ].slice(0, 3);

  const gettingThere: [string, string][] = [
    [t("meetingPoint"), tour.meetingPoint.address],
    [t("directions"), tour.meetingPoint.directions],
    [t("gettingAround"), tour.meetingPoint.transit],
  ];

  const facts = [
    { label: t("factDuration"), value: t("daysCount", { count: tour.durationDays }) },
    { label: t("factGroup"), value: tour.groupType },
    { label: t("factLanguages"), value: t("valLanguages") },
    { label: t("factCancellation"), value: t("valCancellation") },
  ];

  const previewStops = tour.itinerary.slice(0, ITINERARY_PREVIEW);
  const restStops = tour.itinerary.slice(ITINERARY_PREVIEW);
  const shownReviews = reviews.slice(0, 4);
  const restReviews = reviews.slice(4);

  const canonicalUrl = `${SITE_URL}/tours/${slug}`;
  const abs = (u: string) => (u.startsWith("http") ? u : `${SITE_URL}${u}`);
  const tourLd = {
    "@context": "https://schema.org",
    "@type": "TouristTrip",
    name: tour.title,
    description: clampDescription(tour.summary, 300),
    url: canonicalUrl,
    image: tour.gallery.map(abs),
    touristType: tour.groupType,
    offers: {
      "@type": "Offer",
      price: Math.round(tour.priceCents / 100),
      priceCurrency: "USD",
      availability: "https://schema.org/InStock",
      url: canonicalUrl,
    },
    itinerary: {
      "@type": "ItemList",
      numberOfItems: tour.itinerary.length,
      itemListElement: tour.itinerary.map((stop, i) => ({
        "@type": "ListItem",
        position: i + 1,
        item: {
          "@type": "TouristAttraction",
          name: stop.title,
          description: stop.text,
        },
      })),
    },
    ...(stats.total > 0
      ? {
          aggregateRating: {
            "@type": "AggregateRating",
            ratingValue: Number(stats.average.toFixed(2)),
            reviewCount: stats.total,
            bestRating: 5,
            worstRating: 1,
          },
          review: reviews.map((r) => ({
            "@type": "Review",
            author: { "@type": "Person", name: r.authorName },
            reviewRating: {
              "@type": "Rating",
              ratingValue: r.rating,
              bestRating: 5,
              worstRating: 1,
            },
            reviewBody: r.text,
          })),
        }
      : {}),
  };

  return (
    <>
      <JsonLd data={tourLd} />
      <div className="mx-auto max-w-[1100px] px-5 pt-8 md:px-10">
        <Link
          href="/destinations"
          className="inline-flex items-center gap-1.5 text-sm text-ink"
        >
          <ArrowLeft className="size-4" />
          {t("backToDestinations")}
        </Link>
      </div>

      <TourGallery
        photos={tour.gallery}
        title={tour.title}
        kicker={`${tour.country} · ${t("daysCount", { count: tour.durationDays })}`}
        alt={tour.title}
      />

      <div className="mx-auto max-w-[1100px] px-5 pt-8 pb-10 md:px-10">
        {/* Rating + quick facts bar */}
        <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
          <a
            href="#reviews"
            className="inline-flex items-center gap-1.5 text-sm text-ink"
          >
            <Star className="size-4 fill-ink text-ink" />
            <span className="font-semibold">{stats.average.toFixed(2)}</span>
            <span className="text-ink-muted">· {t("reviewsCount", { count: stats.total })}</span>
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
                  <TextReveal text={t("overview")} />
                </h2>
                <p className="mt-4 max-w-prose text-ink-body">{tour.summary}</p>
                <ul className="mt-6 grid gap-2.5">
                  {tour.highlights.map((h) => (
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
                  <TextReveal text={t("included")} />
                </h2>
                <div className="mt-5 grid gap-x-10 gap-y-3 sm:grid-cols-2">
                  <ul className="grid gap-3">
                    {tour.included.map((item) => (
                      <li key={item} className="flex gap-3 text-sm text-ink-body">
                        <Check className="mt-0.5 size-4 shrink-0 text-ink" strokeWidth={1.75} />
                        {item}
                      </li>
                    ))}
                  </ul>
                  <ul className="grid gap-3">
                    {tour.excluded.map((item) => (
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
                  <TextReveal text={t("dayByDay")} />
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
                        {t("showMoreDays", { count: restStops.length })}
                      </span>
                      <span className="hidden group-open:inline">{t("showLess")}</span>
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
                  <TextReveal text={t("gettingThere")} />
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
                  {t("whatToBring")}
                </p>
                <ul className="mt-2 flex flex-wrap gap-2">
                  {tour.whatToBring.map((item) => (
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
                    href={mapsLink(coords)}
                    target="_blank"
                    rel="noreferrer"
                    className="mt-3 inline-flex items-center gap-1 text-sm text-ink underline underline-offset-4"
                  >
                    {t("openInMaps")}
                    <ArrowUpRight className="size-3.5" />
                  </a>
                </div>
              </Reveal>
            </section>

            {/* Reviews */}
            <section id="reviews" className="scroll-mt-24">
              <hr className="mt-12 border-hairline" />
              <Reveal className="pt-10">
                <h2 className="text-2xl font-bold tracking-tight text-ink">
                  <TextReveal text={t("reviews")} />
                </h2>

                <div className="mt-6 flex flex-col gap-8 sm:flex-row sm:items-start sm:gap-12">
                  <div className="shrink-0">
                    <div className="flex items-end gap-2">
                      <span className="tracking-display text-5xl font-bold text-ink">
                        {stats.average.toFixed(2)}
                      </span>
                      <StarRating
                        value={stats.average}
                        size="size-5"
                        className="mb-1.5"
                      />
                    </div>
                    <p className="mt-1 text-sm text-ink-muted">
                      {t("reviewsCount", { count: stats.total })}
                    </p>
                    <p className="mt-0.5 font-mono text-[11px] uppercase tracking-wider text-ink-muted-soft">
                      {t("verifiedOnly")}
                    </p>
                  </div>

                  <ul className="grid flex-1 content-center gap-1.5 sm:max-w-sm">
                    {stats.distribution.map(({ stars: s, count }) => (
                      <li
                        key={s}
                        className="flex items-center gap-3 text-xs text-ink-muted"
                      >
                        <span className="w-3 text-right tabular-nums">{s}</span>
                        <span className="h-1.5 flex-1 overflow-hidden rounded-full bg-surface-soft">
                          <span
                            className="block h-full rounded-full bg-ink"
                            style={{
                              width: `${stats.total ? (count / stats.total) * 100 : 0}%`,
                            }}
                          />
                        </span>
                        <span className="w-8 text-right font-mono tabular-nums">
                          {count}
                        </span>
                      </li>
                    ))}
                  </ul>
                </div>

                <ul className="mt-10 border-t border-hairline">
                  {shownReviews.map((review) => (
                    <ReviewCard key={review.id} review={review} />
                  ))}
                </ul>
                {restReviews.length > 0 && (
                  <details className="group">
                    <summary className="mt-5 inline-flex cursor-pointer list-none items-center gap-1.5 text-sm font-medium text-ink underline-offset-4 hover:underline">
                      <span className="group-open:hidden">
                        {t("showMoreReviews", { count: restReviews.length })}
                      </span>
                      <span className="hidden group-open:inline">{t("showLess")}</span>
                    </summary>
                    <ul className="border-t border-hairline">
                      {restReviews.map((review) => (
                        <ReviewCard key={review.id} review={review} />
                      ))}
                    </ul>
                  </details>
                )}

                <div className="mt-10 rounded-lg border border-hairline p-6">
                  <h3 className="text-base font-semibold text-ink">
                    {t("leaveReview")}
                  </h3>
                  <p className="mt-1 text-sm text-ink-muted">
                    {t("leaveReviewNote")}
                  </p>
                  <ReviewForm slug={slug} className="mt-5" />
                </div>
              </Reveal>
            </section>

            {/* Good to know */}
            <section>
              <hr className="mt-12 border-hairline" />
              <Reveal className="pt-10">
                <h2 className="text-2xl font-bold tracking-tight text-ink">
                  <TextReveal text={t("goodToKnow")} />
                </h2>
                <div className="mt-4 border-t border-hairline">
                  {tour.faqs.map((faq) => (
                    <details
                      key={faq.q}
                      className="group border-b border-hairline py-4"
                    >
                      <summary className="flex cursor-pointer list-none items-center justify-between gap-4 text-sm font-medium text-ink">
                        {faq.q}
                        <Plus className="size-4 shrink-0 text-ink-muted transition-transform duration-200 ease-out group-open:rotate-45" />
                      </summary>
                      <p className="mt-2 max-w-prose text-sm text-ink-body">
                        {faq.a}
                      </p>
                    </details>
                  ))}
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
                <span className="text-sm text-ink-muted">{t("perPerson")}</span>
              </div>
              <Link
                href={`/register?tour=${tour.slug}`}
                className={cn(buttonVariants({ size: "cta" }), "mt-4 w-full")}
              >
                {t("reserve")}
              </Link>
              <p className="mt-3 text-center text-sm text-ink-muted">
                {t("notChargedYet")}
              </p>
              <ul className="mt-5 grid gap-2 border-t border-hairline pt-5 font-mono text-xs text-ink-muted">
                <li>{t("freeCancellation")}</li>
                <li>{t("payLater")}</li>
                <li>{tour.durationDays} days · {tour.groupType}</li>
              </ul>
            </div>
            <p className="mt-4 text-center text-sm text-ink-muted">
              {t("questions")}{" "}
              <Link href="/contact" className="text-ink underline underline-offset-4">
                {t("contactUs")}
              </Link>
            </p>
          </aside>
        </div>

        {related.length > 0 && (
          <section className="mt-16">
            <hr className="border-hairline" />
            <Reveal className="pt-10">
              <h2 className="text-2xl font-bold tracking-tight text-ink">
                <TextReveal text={t("alsoLike")} />
              </h2>
              <div className="mt-8 grid gap-x-6 gap-y-10 sm:grid-cols-2 lg:grid-cols-3">
                {related.map((t) => (
                  <TourCard key={t.id} tour={t} />
                ))}
              </div>
            </Reveal>
          </section>
        )}
      </div>
    </>
  );
}

function ItineraryRow({
  index,
  stop,
}: {
  index: number;
  stop: ItineraryStop;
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

function ReviewCard({ review }: { review: Review }) {
  const initials = review.authorName
    .split(" ")
    .map((w) => w[0])
    .slice(0, 2)
    .join("");

  return (
    <li className="border-b border-hairline py-6">
      <div className="flex items-center gap-3">
        <span className="flex size-9 shrink-0 items-center justify-center rounded-full bg-surface-soft font-mono text-xs text-ink">
          {initials}
        </span>
        <div className="min-w-0">
          <p className="text-sm font-semibold text-ink">{review.authorName}</p>
          <p className="font-mono text-[11px] uppercase tracking-wider text-ink-muted">
            {[review.country, review.date].filter(Boolean).join(" · ")}
          </p>
        </div>
        <StarRating
          value={review.rating}
          size="size-3.5"
          className="ml-auto shrink-0"
        />
      </div>
      <p className="mt-3 max-w-prose text-sm text-ink-body">{review.text}</p>
    </li>
  );
}
