import type { Metadata } from "next";
import { Link } from "@/lib/i18n/navigation";
import { HelpCircle } from "lucide-react";
import { getTranslations } from "next-intl/server";
import { Reveal } from "@/components/ui/reveal";
import { CtaBand } from "@/components/home/cta-band";
import { buttonVariants } from "@/components/ui/button";
import { cn } from "@/lib/utils";
import { pageMeta } from "@/lib/seo";

export async function generateMetadata(): Promise<Metadata> {
  const t = await getTranslations("seo");
  const m = t.raw("help") as { title: string; description: string };
  return pageMeta({ ...m, path: "/help" });
}

export default async function HelpPage() {
  const [t, tc] = await Promise.all([
    getTranslations("help"),
    getTranslations("contact"),
  ]);
  const details = tc.raw("details") as { label: string; value: string }[];
  const email = details.find((d) => d.label === "Email")?.value ?? "";
  const faqs = t.raw("faqs") as { question: string; answer: string }[];

  return (
    <>
      <div className="px-5 py-12 md:px-10 lg:px-20">
        <Reveal>
          <HelpCircle className="size-8 text-rausch" strokeWidth={1.7} />
          <h1 className="mt-4 text-3xl font-bold tracking-tight text-ink">
            {t("title")}
          </h1>
          <p className="mt-1 mb-8 max-w-[600px] text-ink-muted">
            {t("intro", { email })}
          </p>
        </Reveal>

        <Reveal className="max-w-[720px]" delay={100}>
          <div className="divide-y divide-hairline border-t border-hairline">
            {faqs.map((faq) => (
              <div key={faq.question} className="py-6">
                <h3 className="mb-2 text-base font-semibold text-ink">
                  {faq.question}
                </h3>
                <p className="text-sm text-ink-body">{faq.answer}</p>
              </div>
            ))}
          </div>
        </Reveal>

        <Reveal delay={150}>
          <div className="mt-10 flex flex-wrap items-center gap-4 rounded-2xl border border-hairline bg-surface-soft/60 px-6 py-5">
            <p className="text-sm text-ink-body">{t("stuck")}</p>
            <Link
              href="/contact"
              className={cn(buttonVariants({ size: "pill" }), "ml-auto")}
            >
              {t("contactCta")}
            </Link>
          </div>
        </Reveal>
      </div>

      <CtaBand />
    </>
  );
}
