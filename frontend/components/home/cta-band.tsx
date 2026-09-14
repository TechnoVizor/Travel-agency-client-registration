import { Link } from "@/lib/i18n/navigation";
import { getTranslations } from "next-intl/server";
import { AuroraGrain } from "@/components/ui/aurora-grain";
import { buttonVariants } from "@/components/ui/button";
import { cn } from "@/lib/utils";

export async function CtaBand() {
  const t = await getTranslations("home");
  return (
    <section className="my-16 px-5 md:px-10 lg:px-20 md:my-24">
      <div className="relative mx-auto max-w-6xl overflow-hidden rounded-[2rem] bg-surface-inverse ring-1 ring-white/10">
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
            {t("ctaTitle")}
          </h2>
          <p className="max-w-md text-sm text-white/70 md:text-base">
            {t("ctaSubtitle")}
          </p>
          <Link
            href="/destinations"
            className={cn(
              buttonVariants({ size: "pill" }),
              "bg-white text-surface-inverse shadow-float hover:bg-white/90",
            )}
          >
            {t("ctaButton")}
          </Link>
        </div>
      </div>
    </section>
  );
}
