import type { Metadata } from "next";
import { CalendarCheck, CalendarClock, CalendarX } from "lucide-react";
import { getTranslations } from "next-intl/server";
import { Reveal } from "@/components/ui/reveal";
import { CtaBand } from "@/components/home/cta-band";
import { pageMeta } from "@/lib/seo";

export async function generateMetadata(): Promise<Metadata> {
  const t = await getTranslations("seo");
  const m = t.raw("cancellations") as { title: string; description: string };
  return pageMeta({ ...m, path: "/cancellations" });
}

const ICONS = [CalendarCheck, CalendarClock, CalendarX];

export default async function CancellationsPage() {
  const t = await getTranslations("cancellations");
  const tiers = t.raw("tiers") as {
    window: string;
    refund: string;
    detail: string;
  }[];

  return (
    <>
      <div className="px-5 py-12 md:px-10 lg:px-20">
        <Reveal>
          <h1 className="text-3xl font-bold tracking-tight text-ink">
            {t("title")}
          </h1>
          <p className="mt-1 mb-8 max-w-[600px] text-ink-muted">{t("intro")}</p>
        </Reveal>

        <Reveal delay={100}>
          <div className="grid max-w-[900px] gap-6 sm:grid-cols-3">
            {tiers.map((tier, i) => {
              const Icon = ICONS[i];
              return (
                <div
                  key={tier.window}
                  className="rounded-xl border border-hairline p-5 transition-shadow hover:shadow-float"
                >
                  <Icon className="size-6 text-rausch" strokeWidth={1.7} />
                  <div className="mt-3 text-sm font-medium text-ink-muted">
                    {tier.window}
                  </div>
                  <div className="mt-1 mb-2 text-xl font-bold text-ink">
                    {tier.refund}
                  </div>
                  <p className="text-sm text-ink-body">{tier.detail}</p>
                </div>
              );
            })}
          </div>
        </Reveal>

        <Reveal delay={150}>
          <p className="mt-10 max-w-[600px] text-sm text-ink-muted">
            {t("reschedule")}
          </p>
        </Reveal>
      </div>

      <CtaBand />
    </>
  );
}
