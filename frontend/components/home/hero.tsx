import { PhotoPlate } from "@/components/photo-plate";
import { HeroSearch } from "@/components/home/hero-search";

const HERO_PHOTO =
  "https://images.unsplash.com/photo-1488646953014-85cb44e25828?auto=format&fit=crop&w=1920&q=60";

export function Hero() {
  return (
    <section className="px-5 pt-8 md:px-10 lg:px-20">
      <div className="mx-auto max-w-[1280px]">
        <PhotoPlate
          src={HERO_PHOTO}
          alt="Two travelers looking out over a valley"
          ratio="16 / 7"
          sizes="(max-width: 1280px) 100vw, 1280px"
          priority
          className="rounded-xl"
        >
          <div className="absolute inset-0 flex flex-col justify-center gap-4 bg-gradient-to-r from-black/45 to-transparent px-8 md:px-12">
            <h1 className="max-w-xl text-3xl font-bold leading-tight tracking-tight text-white md:text-[44px]">
              Inspiration for future getaways
            </h1>
            <p className="max-w-md text-white/90">
              Small-group trips and tailor-made itineraries, planned by travelers
              who&apos;ve been there.
            </p>
          </div>
        </PhotoPlate>

        <div className="-mt-8 flex justify-center px-2">
          <HeroSearch />
        </div>
      </div>
    </section>
  );
}
