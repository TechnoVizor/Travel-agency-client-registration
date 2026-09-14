import { Link } from "@/lib/i18n/navigation";
import { getTranslations } from "next-intl/server";
import { AuroraGrain } from "@/components/ui/aurora-grain";
import { buttonVariants } from "@/components/ui/button";
import { cn } from "@/lib/utils";

export default async function NotFound() {
  const t = await getTranslations("notFound");
  return (
    <section
      className="relative flex flex-col items-center justify-center overflow-hidden bg-surface-inverse px-6 py-24 text-center"
      style={{ minHeight: "calc(100dvh - 4rem)" }}
    >
      <AuroraGrain />
      <div className="relative z-10 flex flex-col items-center gap-6">
        <p
          className="font-mono text-xs text-white/40"
          style={{ letterSpacing: "0.2em" }}
        >
          {t("label")}
        </p>
        <h1 className="tracking-display max-w-2xl text-4xl font-bold text-balance text-white md:text-6xl">
          {t("title")}
        </h1>
        <p className="max-w-sm text-sm text-white/60 md:text-base">{t("body")}</p>
        <Link
          href="/"
          className={cn(
            buttonVariants({ size: "pill" }),
            "bg-white text-surface-inverse shadow-float hover:bg-white/90",
          )}
        >
          {t("cta")}
        </Link>
      </div>
    </section>
  );
}
