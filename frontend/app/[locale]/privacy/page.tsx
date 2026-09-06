import type { Metadata } from "next";
import { ShieldCheck } from "lucide-react";
import { getTranslations } from "next-intl/server";
import { Reveal } from "@/components/ui/reveal";
import { pageMeta } from "@/lib/seo";

export async function generateMetadata(): Promise<Metadata> {
  const t = await getTranslations("seo");
  const m = t.raw("privacy") as { title: string; description: string };
  return pageMeta({ ...m, path: "/privacy" });
}

export default async function PrivacyPage() {
  const t = await getTranslations("legal");
  const sections = t.raw("privacySections") as { title: string; text: string }[];

  return (
    <div className="px-5 py-12 md:px-10 lg:px-20">
      <Reveal>
        <ShieldCheck className="size-8 text-rausch" strokeWidth={1.7} />
        <h1 className="mt-4 text-3xl font-bold tracking-tight text-ink">
          {t("privacyTitle")}
        </h1>
        <p className="mt-1 mb-8 text-ink-muted">{t("privacyUpdated")}</p>
      </Reveal>

      <Reveal className="max-w-[720px]" delay={100}>
        <div className="divide-y divide-hairline border-t border-hairline">
          {sections.map((section) => (
            <div key={section.title} className="py-6">
              <h3 className="mb-2 text-base font-semibold text-ink">
                {section.title}
              </h3>
              <p className="text-sm text-ink-body">{section.text}</p>
            </div>
          ))}
        </div>
      </Reveal>
    </div>
  );
}
