import type { Metadata } from "next";
import { Accessibility as AccessibilityIcon } from "lucide-react";
import { getTranslations } from "next-intl/server";
import { Reveal } from "@/components/ui/reveal";
import { pageMeta } from "@/lib/seo";

export async function generateMetadata(): Promise<Metadata> {
  const t = await getTranslations("seo");
  const m = t.raw("accessibility") as { title: string; description: string };
  return pageMeta({ ...m, path: "/accessibility" });
}

export default async function AccessibilityPage() {
  const [t, tc] = await Promise.all([
    getTranslations("accessibility"),
    getTranslations("contact"),
  ]);
  const details = tc.raw("details") as { label: string; value: string }[];
  const email = details.find((d) => d.label === "Email")?.value ?? "";

  return (
    <div className="px-5 py-12 md:px-10 lg:px-20">
      <Reveal>
        <AccessibilityIcon className="size-8 text-rausch" strokeWidth={1.7} />
        <h1 className="mt-4 text-3xl font-bold tracking-tight text-ink">
          {t("title")}
        </h1>
      </Reveal>

      <Reveal delay={100}>
        <div className="mt-6 grid max-w-[720px] gap-6 text-ink-body">
          <p>{t("p1")}</p>
          <p>{t("p2")}</p>
          <p>{t("p3", { email })}</p>
        </div>
      </Reveal>
    </div>
  );
}
