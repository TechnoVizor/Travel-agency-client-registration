import { getTranslations } from "next-intl/server";
import { Users, MapPin, Compass, BadgeCheck } from "lucide-react";
import { Reveal } from "@/components/ui/reveal";
import { TextReveal } from "@/components/ui/text-reveal";

const ICONS = [Users, MapPin, Compass, BadgeCheck];

export async function WhyStrip() {
  const t = await getTranslations("home");
  const points = t.raw("whyPoints") as { title: string; text: string }[];
  return (
    <div className="px-5 md:px-10 lg:px-20">
      <hr className="border-hairline" />
      <Reveal className="pt-12">
        <h2 className="mb-8 text-2xl font-bold tracking-tight text-ink md:text-3xl">
          <TextReveal text={t("whyTitle")} />
        </h2>
        <div className="grid gap-x-6 gap-y-8 sm:grid-cols-2 lg:grid-cols-4">
          {points.map((point, i) => {
            const Icon = ICONS[i] ?? Compass;
            return (
              <div key={point.title}>
                <span className="mb-4 flex size-10 items-center justify-center rounded-lg border border-hairline text-ink transition-all duration-200 hover:scale-105 hover:border-ink">
                  <Icon className="size-4" strokeWidth={1.75} />
                </span>
                <h3 className="text-base font-semibold text-ink">
                  {point.title}
                </h3>
                <p className="mt-1 text-sm text-ink-muted">{point.text}</p>
              </div>
            );
          })}
        </div>
      </Reveal>
    </div>
  );
}
