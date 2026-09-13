import { getTranslations } from "next-intl/server";
import { CountUp } from "@/components/ui/count-up";
import { Reveal } from "@/components/ui/reveal";
import { TextReveal } from "@/components/ui/text-reveal";

export async function TrustMetrics() {
  const t = await getTranslations("home");
  const stats = t.raw("trustStats") as { value: string; label: string }[];
  return (
    <div className="px-5 md:px-10 lg:px-20">
      <hr className="border-hairline" />
      <Reveal className="pt-12">
        <h2 className="mb-8 text-2xl font-bold tracking-tight text-ink md:text-3xl">
          <TextReveal text={t("trustTitle")} />
        </h2>
        <div className="grid grid-cols-2 gap-x-6 gap-y-8 sm:grid-cols-4">
          {stats.map((stat) => (
            <div key={stat.label}>
              <div className="text-4xl font-bold text-ink">
                <CountUp value={stat.value} />
              </div>
              <div className="mt-1 text-sm text-ink-muted">{stat.label}</div>
            </div>
          ))}
        </div>
      </Reveal>
    </div>
  );
}
