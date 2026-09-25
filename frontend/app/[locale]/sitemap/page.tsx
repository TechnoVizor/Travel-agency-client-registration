import type { Metadata } from "next";
import { Link } from "@/lib/i18n/navigation";
import { Compass, Building2, LifeBuoy, Scale, UserCircle } from "lucide-react";
import { getTranslations } from "next-intl/server";
import { Reveal } from "@/components/ui/reveal";
import { pageMeta } from "@/lib/seo";

export async function generateMetadata(): Promise<Metadata> {
  const t = await getTranslations("seo");
  const m = t.raw("sitemap") as { title: string; description: string };
  return pageMeta({ ...m, path: "/sitemap" });
}

const ICONS = [Compass, Building2, LifeBuoy, Scale, UserCircle];

type SitemapCol = { title: string; links: { label: string; href: string }[] };

export default async function SitemapPage() {
  const t = await getTranslations("sitemap");
  const sections = t.raw("sections") as SitemapCol[];

  return (
    <div className="px-5 py-12 md:px-10 lg:px-20">
      <Reveal>
        <h1 className="text-3xl font-bold tracking-tight text-ink">{t("title")}</h1>
        <p className="mt-1 mb-8 text-ink-muted">{t("intro")}</p>
      </Reveal>

      <Reveal delay={100}>
        <div className="grid gap-6 sm:grid-cols-2 lg:grid-cols-3">
          {sections.map((col, i) => {
            const Icon = ICONS[i % ICONS.length];
            return (
              <div
                key={col.title}
                className="rounded-xl border border-hairline p-5 transition-shadow hover:shadow-float"
              >
                <Icon className="size-6 text-rausch" strokeWidth={1.7} />
                <h2 className="mt-3 mb-3 text-sm font-medium text-ink">
                  {col.title}
                </h2>
                <ul className="grid gap-2.5">
                  {col.links.map((link) => (
                    <li key={link.href}>
                      <Link
                        href={link.href}
                        className="text-sm text-ink-body hover:text-rausch"
                      >
                        {link.label}
                      </Link>
                    </li>
                  ))}
                </ul>
              </div>
            );
          })}
        </div>
      </Reveal>
    </div>
  );
}
