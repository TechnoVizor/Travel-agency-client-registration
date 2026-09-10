import type { Metadata } from "next";
import { Link } from "@/i18n/navigation";
import { notFound } from "next/navigation";
import { ArrowLeft, ArrowUpRight, Check, Download, Plus, Star, X } from "lucide-react";
import { Reveal } from "@/components/ui/reveal";
import { TextReveal } from "@/components/ui/text-reveal";
import { TourCard } from "@/components/home/tour-card";
import { TourGallery } from "@/components/tours/tour-gallery";
import { TourMap } from "@/components/tours/tour-map";
import { BookingPanel } from "@/components/tours/booking-panel";
import { StarRating } from "@/components/tours/star-rating";
import { HotelCard } from "@/components/tours/hotel-card";
import { getTranslations } from "next-intl/server";
import {
  getTourDetail,
  getTours,
  getCitySummary,
  getCityHotels,
} from "@/lib/catalog";
import { pageMeta, clampDescription, SITE_URL } from "@/lib/seo";
import { API_URL } from "@/lib/api";
import { JsonLd } from "@/components/seo/json-ld";
import type { ItineraryStop } from "@/lib/types";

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

export default async function TourDetailPage({
  params,
}: {
  params: Promise<{ slug: string }>;
}) {
  const { slug } = await params;
  const [t, tour, allTours] = await Promise.all([
    getTranslations("tour"),
    getTourDetail(slug),
    getTours(),
  ]);
  if (!tour) notFound();

  const [citySummary, cityHotels] = await Promise.all([
    getCitySummary(tour.city),
    getCityHotels(tour.city),
  ]);

  const coords: [number, number] =
    tour.lat != null && tour.lng != null ? [tour.lat, tour.lng] : FALLBACK_COORDS;

  const related = [
    ...allTours.filter((t) => t.slug !== slug && t.country === tour.country),
    ...allTours.filter((t) => t.slug !== slug && t.country !== tour.country),
  ].slice(0, 3);

  const gettingThere: [string, string][] = tour.meetingPoint
    ? [
        [t("meetingPoint"), tour.meetingPoint.address],
        [t("directions"), tour.meetingPoint.directions],
        [t("gettingAround"), tour.meetingPoint.transit],
      ]
    : [];

  const facts = [
    { label: t("factDuration"), value: t("daysCount", { count: tour.durationDays }) },
    { label: t("factGroup"), value: tour.groupType },
    { label: t("factLanguages"), value: t("valLanguages") },
    { label: t("factCancellation"), value: t("valCancellation") },
  ];

  const previewStops = tour.itinerary.slice(0, ITINERARY_PREVIEW);
  const restStops = tour.itinerary.slice(ITINERARY_PREVIEW);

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
    ...(tour.reviewCount > 0
      ? {
          aggregateRating: {
            "@type": "AggregateRating",
            ratingValue: Number(tour.rating.toFixed(2)),
            reviewCount: tour.reviewCount,
            bestRating: 5,
            worstRating: 1,
          },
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
            <span className="font-semibold">{tour.rating.toFixed(2)}</span>
            <span className="text-ink-muted">· {t("reviewsCount", { count: tour.reviewCount })}</span>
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
                {gettingThere.length > 0 && (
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
                )}

                {tour.whatToBring.length > 0 && (
                  <>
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
                  </>
                )}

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

            {/* About the destination (real Wikipedia summary, always
                visible - not gated behind a hover card, so it actually
                gets read) */}
            {citySummary && (
              <section>
                <hr className="mt-12 border-hairline" />
                <Reveal className="pt-10">
                  <h2 className="text-2xl font-bold tracking-tight text-ink">
                    <TextReveal text={t("aboutArea", { country: tour.city })} />
                  </h2>
                  <div className="mt-6 flex flex-col gap-6 sm:flex-row sm:items-start">
                    {citySummary.thumbnailUrl && (
                      <img
                        src={citySummary.thumbnailUrl}
                        alt=""
                        loading="lazy"
                        decoding="async"
                        className="w-full shrink-0 rounded-lg object-cover sm:w-56"
                      />
                    )}
                    <div>
                      <p className="max-w-prose text-ink-body">{citySummary.extract}</p>
                      {citySummary.wikipediaUrl && (
                        <a
                          href={citySummary.wikipediaUrl}
                          target="_blank"
                          rel="noreferrer"
                          className="mt-3 inline-flex items-center gap-1 text-sm text-ink underline underline-offset-4"
                        >
                          {t("readMoreWikipedia")}
                          <ArrowUpRight className="size-3.5" />
                        </a>
                      )}
                    </div>
                  </div>
                </Reveal>
              </section>
            )}

            {/* Where to stay (real Booking.com listings via StayAPI) */}
            {cityHotels.hotels.length > 0 && (
              <section>
                <hr className="mt-12 border-hairline" />
                <Reveal className="pt-10">
                  <h2 className="text-2xl font-bold tracking-tight text-ink">
                    <TextReveal text={t("whereToStay")} />
                  </h2>
                  <div className="mt-6 grid gap-x-6 gap-y-8 sm:grid-cols-2 lg:grid-cols-3">
                    {cityHotels.hotels.map((hotel) => (
                      <HotelCard key={hotel.hotelId} hotel={hotel} />
                    ))}
                  </div>
                  {cityHotels.searchUrl && (
                    <a
                      href={cityHotels.searchUrl}
                      target="_blank"
                      rel="noreferrer"
                      className="mt-6 inline-flex items-center gap-1 text-sm text-ink underline underline-offset-4"
                    >
                      {t("moreHotelsOnBooking")}
                      <ArrowUpRight className="size-3.5" />
                    </a>
                  )}
                </Reveal>
              </section>
            )}

            {/* Reviews - Viator's own aggregate rating, not a local
                traveller-submitted pool: there's nothing of ours to post a
                review to, so no composer here. */}
            {tour.reviewCount > 0 && (
              <section id="reviews" className="scroll-mt-24">
                <hr className="mt-12 border-hairline" />
                <Reveal className="pt-10">
                  <h2 className="text-2xl font-bold tracking-tight text-ink">
                    <TextReveal text={t("reviews")} />
                  </h2>

                  <div className="mt-6 flex items-end gap-2">
                    <span className="tracking-display text-5xl font-bold text-ink">
                      {tour.rating.toFixed(2)}
                    </span>
                    <StarRating
                      value={tour.rating}
                      size="size-5"
                      className="mb-1.5"
                    />
                  </div>
                  <p className="mt-1 text-sm text-ink-muted">
                    {t("reviewsCount", { count: tour.reviewCount })}
                  </p>
                  {tour.bookingUrl && (
                    <a
                      href={tour.bookingUrl}
                      target="_blank"
                      rel="noreferrer"
                      className="mt-3 inline-flex items-center gap-1 text-sm text-ink underline underline-offset-4"
                    >
                      {t("readReviewsOnViator")}
                      <ArrowUpRight className="size-3.5" />
                    </a>
                  )}
                </Reveal>
              </section>
            )}

            {/* Good to know */}
            {tour.faqs.length > 0 && (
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
            )}
          </div>

          {/* Booking rail */}
          <aside className="lg:sticky lg:top-24 lg:self-start">
            <BookingPanel
              tourId={tour.id}
              tourSlug={tour.slug}
              priceCents={tour.priceCents}
              currency={tour.currency}
              durationDays={tour.durationDays}
              groupType={tour.groupType}
            />
            <p className="mt-4 text-center text-sm text-ink-muted">
              {t("questions")}{" "}
              <Link href="/contact" className="text-ink underline underline-offset-4">
                {t("contactUs")}
              </Link>
            </p>
            <p className="mt-2 text-center text-sm">
              <a
                href={`${API_URL}/api/v1/tours/${tour.slug}/postcard.pdf`}
                className="inline-flex items-center gap-1.5 text-ink-muted underline underline-offset-4 transition-colors hover:text-ink"
              >
                <Download className="size-3.5" />
                {t("downloadPdf")}
              </a>
            </p>
            {tour.bookingUrl && (
              <p className="mt-2 text-center text-sm">
                <a
                  href={tour.bookingUrl}
                  target="_blank"
                  rel="noreferrer"
                  className="inline-flex items-center gap-1 text-ink-muted underline underline-offset-4"
                >
                  {t("viewOnViator")}
                  <ArrowUpRight className="size-3.5" />
                </a>
              </p>
            )}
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

