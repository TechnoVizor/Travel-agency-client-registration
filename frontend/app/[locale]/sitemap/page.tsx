import type { Metadata } from "next";
import Link from "next/link";
import { Compass, Building2, LifeBuoy, Scale, UserCircle } from "lucide-react";
import { Reveal } from "@/components/ui/reveal";
import { SITE_MAP } from "@/lib/seed-data";

export const metadata: Metadata = { title: "Sitemap" };

const ICONS = [Compass, Building2, LifeBuoy, Scale, UserCircle];

export default function SitemapPage() {
  return (
    <div className="px-5 py-12 md:px-10 lg:px-20">
      <Reveal>
        <h1 className="text-3xl font-bold tracking-tight text-ink">Sitemap</h1>
        <p className="mt-1 mb-8 text-ink-muted">Every page on Farhaven, in one place.</p>
      </Reveal>

      <Reveal delay={100}>
        <div className="grid gap-6 sm:grid-cols-2 lg:grid-cols-3">
          {SITE_MAP.map((col, i) => {
            const Icon = ICONS[i % ICONS.length];
            return (
              <div
                key={col.title}
                className="rounded-xl border border-hairline p-5 transition-shadow hover:shadow-float"
              >
                <Icon className="size-6 text-rausch" strokeWidth={1.7} />
                <h4 className="mt-3 mb-3 text-sm font-medium text-ink">{col.title}</h4>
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
