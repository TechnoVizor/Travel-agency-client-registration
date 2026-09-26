import { Suspense } from "react";
import { ArrowUpRight } from "lucide-react";
import { getTranslations } from "next-intl/server";
import { Reveal } from "@/components/ui/reveal";
import { TextReveal } from "@/components/ui/text-reveal";
import { HotelCard } from "@/components/tours/hotel-card";
import { HotelGrid } from "@/components/tours/hotel-grid";
import { getCityHotels, getCitySummary } from "@/lib/catalog";
import { hotelPhoto } from "@/lib/hotel-photos";

/**
 * The two city blocks on a tour page (Wikipedia blurb, hotels) sit below the
 * fold and their APIs can take seconds on a cold cache (hotels scrape photos).
 * Each one streams in on its own inside <Suspense>, so the tour itself renders
 * without waiting for either. The skeleton keeps the hairline + a rough height
 * so the sections below do not jump far when the real content lands.
 */

function SectionSkeleton({ children }: { children: React.ReactNode }) {
  return (
    <section aria-busy="true">
      <hr className="mt-12 border-hairline" />
      <div className="pt-10">
        <div className="skeleton-shimmer h-8 w-64 rounded" />
        <div className="mt-6">{children}</div>
      </div>
    </section>
  );
}

const AboutSkeleton = (
  <SectionSkeleton>
    <div className="flex flex-col gap-6 sm:flex-row sm:items-start">
      <div className="skeleton-shimmer aspect-[4/3] w-full shrink-0 rounded-lg sm:w-56" />
      <div className="skeleton-shimmer h-40 w-full max-w-prose rounded" />
    </div>
  </SectionSkeleton>
);

const HotelsSkeleton = (
  <SectionSkeleton>
    <div className="grid grid-cols-1 gap-x-6 gap-y-8 sm:grid-cols-2 lg:grid-cols-3">
      {Array.from({ length: 6 }, (_, i) => (
        <div key={i} className="skeleton-shimmer aspect-[4/3] rounded-lg" />
      ))}
    </div>
  </SectionSkeleton>
);

async function CityAbout({ city }: { city: string }) {
  const [t, summary] = await Promise.all([
    getTranslations("tour"),
    getCitySummary(city),
  ]);
  if (!summary) return null;
  return (
    <section>
      <hr className="mt-12 border-hairline" />
      <Reveal className="pt-10">
        <h2 className="text-2xl font-bold tracking-tight text-ink">
          <TextReveal text={t("aboutArea", { country: city })} />
        </h2>
        <div className="mt-6 flex flex-col gap-6 sm:flex-row sm:items-start">
          {summary.thumbnailUrl && (
            <img
              src={summary.thumbnailUrl}
              // Wikimedia sets cookies on its image hosts; a credential-less
              // CORS fetch (it serves ACAO: *) makes the browser drop them.
              crossOrigin="anonymous"
              alt=""
              loading="lazy"
              decoding="async"
              className="w-full shrink-0 rounded-lg object-cover sm:w-56"
            />
          )}
          <div>
            <p className="max-w-prose text-ink-body">{summary.extract}</p>
            <p className="mt-2 max-w-prose text-xs text-ink-muted">
              {t.rich("wikipediaLicense", {
                license: (chunks) => (
                  <a
                    href="https://creativecommons.org/licenses/by-sa/4.0/"
                    target="_blank"
                    rel="noopener noreferrer"
                    className="underline underline-offset-4"
                  >
                    {chunks}
                  </a>
                ),
              })}
            </p>
            {summary.wikipediaUrl && (
              <a
                href={summary.wikipediaUrl}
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
  );
}

async function CityHotels({ city }: { city: string }) {
  const [t, { hotels, searchUrl }] = await Promise.all([
    getTranslations("tour"),
    getCityHotels(city),
  ]);
  if (hotels.length === 0) return null;
  return (
    <section>
      <hr className="mt-12 border-hairline" />
      <Reveal className="pt-10">
        <h2 className="text-2xl font-bold tracking-tight text-ink">
          <TextReveal text={t("whereToStay")} />
        </h2>
        <p className="mt-2 max-w-prose text-sm text-ink-muted">{t("hotelsNote")}</p>
        <HotelGrid>
          {hotels.map((hotel, i) => (
            <HotelCard key={hotel.hotelId} hotel={hotel} photo={hotelPhoto(city, i)} />
          ))}
        </HotelGrid>
        {searchUrl && (
          <a
            href={searchUrl}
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
  );
}

export function CityAboutSection({ city }: { city: string }) {
  return (
    <Suspense fallback={AboutSkeleton}>
      <CityAbout city={city} />
    </Suspense>
  );
}

export function CityHotelsSection({ city }: { city: string }) {
  return (
    <Suspense fallback={HotelsSkeleton}>
      <CityHotels city={city} />
    </Suspense>
  );
}
