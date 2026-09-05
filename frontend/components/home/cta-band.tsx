import Link from "next/link";
import { AuroraGrain } from "@/components/ui/aurora-grain";
import { buttonVariants } from "@/components/ui/button";
import { cn } from "@/lib/utils";

export function CtaBand() {
  return (
    <section className="my-16 px-5 md:px-10 lg:px-20 md:my-24">
      <div className="relative mx-auto max-w-6xl overflow-hidden rounded-[2rem] bg-ink ring-1 ring-white/10">
        <AuroraGrain />
        {/* The one restrained colour moment on an otherwise mono site: a
            single muted-clay glow low-right, heavily blurred, low opacity. */}
        <div
          aria-hidden
          className="pointer-events-none absolute inset-0 scale-110 blur-3xl"
          style={{
            backgroundImage:
              "radial-gradient(60% 80% at 82% 92%, rgba(198,88,58,0.42), transparent 70%)",
          }}
        />

        <div className="relative z-10 flex flex-col items-center gap-6 px-6 py-24 text-center md:py-28">
          <h2 className="tracking-display max-w-2xl text-4xl font-bold text-balance text-white md:text-6xl">
            Your next trip is one click away
          </h2>
          <p className="max-w-md text-sm text-white/70 md:text-base">
            Browse the full catalogue and find the trip that fits.
          </p>
          <Link
            href="/destinations"
            className={cn(
              buttonVariants({ size: "pill" }),
              "bg-white text-ink shadow-float hover:bg-white/90",
            )}
          >
            Find your tour
          </Link>
        </div>
      </div>
    </section>
  );
}
