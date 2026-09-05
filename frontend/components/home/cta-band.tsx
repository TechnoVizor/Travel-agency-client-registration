import Link from "next/link";
import { buttonVariants } from "@/components/ui/button";
import { cn } from "@/lib/utils";

export function CtaBand() {
  return (
    <section className="my-16 px-5 md:px-10 lg:px-20 md:my-24">
      <div className="relative mx-auto max-w-6xl overflow-hidden rounded-[2rem] bg-ink ring-1 ring-white/10">
        {/* Aurora — soft greyscale light bands drifting across the near-black
            card, masked to fade toward the centre so the copy stays calm. */}
        <div
          aria-hidden
          className="pointer-events-none absolute inset-0 overflow-hidden"
          style={{
            maskImage:
              "radial-gradient(ellipse 68% 62% at 50% 50%, transparent 12%, #000 82%)",
            WebkitMaskImage:
              "radial-gradient(ellipse 68% 62% at 50% 50%, transparent 12%, #000 82%)",
          }}
        >
          <div
            className="cta-aurora absolute -inset-1/4 blur-3xl"
            style={{
              backgroundImage: [
                "radial-gradient(40% 52% at 24% 28%, rgba(255,255,255,0.17), transparent 70%)",
                "radial-gradient(46% 56% at 82% 22%, rgba(255,255,255,0.10), transparent 70%)",
                "radial-gradient(52% 60% at 62% 92%, rgba(255,255,255,0.08), transparent 70%)",
              ].join(","),
            }}
          />
        </div>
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
        {/* Fine film grain — the "expensive poster" texture. Static SVG
            turbulence, overlay-blended, faded toward the centre. */}
        <div
          aria-hidden
          className="pointer-events-none absolute inset-0 mix-blend-soft-light"
          style={{
            opacity: 0.5,
            backgroundImage:
              "url(\"data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='160' height='160'%3E%3Cfilter id='n'%3E%3CfeTurbulence type='fractalNoise' baseFrequency='0.85' numOctaves='2' stitchTiles='stitch'/%3E%3C/filter%3E%3Crect width='100%25' height='100%25' filter='url(%23n)'/%3E%3C/svg%3E\")",
            maskImage:
              "radial-gradient(ellipse 78% 72% at 50% 50%, rgba(0,0,0,0.35) 4%, #000 85%)",
            WebkitMaskImage:
              "radial-gradient(ellipse 78% 72% at 50% 50%, rgba(0,0,0,0.35) 4%, #000 85%)",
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
