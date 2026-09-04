import { Hero } from "@/components/home/hero";
import { CategoryStrip } from "@/components/home/category-strip";
import { SectionHeading } from "@/components/home/section-heading";
import { TourCard } from "@/components/home/tour-card";
import { ExperienceCard } from "@/components/home/experience-card";
import { JournalCard } from "@/components/home/journal-card";
import { CityLink } from "@/components/home/city-link";
import { CtaBand } from "@/components/home/cta-band";
import { Reveal } from "@/components/ui/reveal";
import { getTours, getExperiences, getJournal } from "@/lib/catalog";
import { DESTINATIONS } from "@/lib/seed-data";

export default async function Home() {
  const [tours, experiences, journal] = await Promise.all([
    getTours(),
    getExperiences(),
    getJournal(),
  ]);

  return (
    <>
      <Hero />

      <div className="px-5 md:px-10 lg:px-20">
        <section className="pt-10">
          <CategoryStrip />
        </section>

        <Reveal className="pt-12">
          <section>
            <SectionHeading title="Popular tours" seeAllHref="/destinations" />
            <div className="grid grid-cols-2 gap-x-4 gap-y-8 sm:grid-cols-3 lg:grid-cols-6">
              {tours.map((tour) => (
                <TourCard key={tour.id} tour={tour} />
              ))}
            </div>
          </section>
        </Reveal>

        <Reveal className="pt-12">
          <section>
            <SectionHeading title="New experiences" />
            <div className="grid auto-rows-[200px] grid-flow-dense grid-cols-2 gap-4 sm:grid-cols-4 sm:auto-rows-[220px]">
              {experiences.map((experience, index) => (
                <ExperienceCard key={experience.id} experience={experience} index={index} />
              ))}
            </div>
          </section>
        </Reveal>

        <Reveal className="pt-12">
          <section>
            <SectionHeading title="Popular destinations" seeAllHref="/destinations" />
            <div className="grid grid-cols-2 gap-x-8 gap-y-2 sm:grid-cols-3">
              {DESTINATIONS.map((destination) => (
                <CityLink
                  key={destination.city}
                  city={destination.city}
                  detail={destination.detail}
                />
              ))}
            </div>
          </section>
        </Reveal>

        <Reveal className="pb-4 pt-12">
          <section>
            <SectionHeading title="From the journal" seeAllHref="/journal" />
            <div className="grid grid-cols-1 gap-x-4 gap-y-8 sm:grid-cols-3">
              {journal.map((post) => (
                <JournalCard key={post.id} post={post} />
              ))}
            </div>
          </section>
        </Reveal>
      </div>

      <CtaBand />
    </>
  );
}
