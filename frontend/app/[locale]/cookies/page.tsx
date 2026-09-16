import type { Metadata } from "next";
import { Cookie } from "lucide-react";
import { getTranslations } from "next-intl/server";
import { Reveal } from "@/components/ui/reveal";
import { Button } from "@/components/ui/button";
import { pageMeta } from "@/lib/seo";

export async function generateMetadata(): Promise<Metadata> {
  const t = await getTranslations("seo");
  const m = t.raw("cookies") as { title: string; description: string };
  return pageMeta({ ...m, path: "/cookies" });
}

export default async function CookiesPage() {
  const t = await getTranslations("legal");
  const sections = t.raw("cookiesSections") as { title: string; text: string }[];

  return (
    <div className="px-5 py-12 md:px-10 lg:px-20">
      <Reveal>
        <Cookie className="size-8 text-rausch" strokeWidth={1.7} />
        <h1 className="mt-4 text-3xl font-bold tracking-tight text-ink">
          {t("cookiesTitle")}
        </h1>
        <p className="mt-1 mb-8 text-ink-muted">{t("cookiesUpdated")}</p>
      </Reveal>

      <Reveal className="max-w-[720px]" delay={100}>
        {/* CookieYes' documented hook for reopening its own banner: any
            element with this class becomes a "revisit consent" trigger. */}
        <Button type="button" className="cky-banner-element">
          {t("cookieSettingsButton")}
        </Button>
      </Reveal>

      <Reveal className="max-w-[720px]" delay={150}>
        <div className="mt-8 divide-y divide-hairline border-t border-hairline">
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
