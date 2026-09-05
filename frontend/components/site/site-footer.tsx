import Link from "next/link";
import { Compass } from "lucide-react";
import { BrandReveal } from "@/components/site/brand-reveal";
import { FOOTER_COLUMNS } from "@/lib/seed-data";

const LEGAL = ["Privacy", "Terms", "Sitemap"];

const LINK_HREFS: Record<string, string> = {
  "About us": "/about",
  Journal: "/journal",
  Contact: "/contact",
  "Help center": "/help",
  "Cancellation options": "/cancellations",
  "Trust & safety": "/trust-safety",
  "Privacy policy": "/privacy",
  "Terms of service": "/terms",
  Accessibility: "/accessibility",
  Privacy: "/privacy",
  Terms: "/terms",
  Sitemap: "/sitemap",
};

export function SiteFooter() {
  return (
    <footer className="border-t border-hairline bg-canvas">
      <div className="px-5 py-12 md:px-10 lg:px-20">
        <div className="flex items-center gap-2 pb-8">
          <Compass className="size-5 text-rausch" strokeWidth={1.75} />
          <span className="text-lg font-bold tracking-tight text-ink">Farhaven</span>
        </div>

        <div className="grid gap-8 pb-10 sm:grid-cols-3">
          {FOOTER_COLUMNS.map((col) => (
            <div key={col.title}>
              <h4 className="mb-4 text-sm font-medium text-ink">{col.title}</h4>
              <ul className="grid gap-3">
                {col.links.map((link) => (
                  <li key={link}>
                    <Link
                      href={LINK_HREFS[link] ?? "#"}
                      className="text-sm text-ink-body hover:text-rausch"
                    >
                      {link}
                    </Link>
                  </li>
                ))}
              </ul>
            </div>
          ))}
        </div>

        <div className="flex flex-wrap items-center gap-3 border-t border-hairline pt-6 text-[13px] text-ink-muted">
          <span>© 2026 Farhaven Travel Co.</span>
          {LEGAL.map((item) => (
            <span key={item} className="flex items-center gap-3">
              <span aria-hidden>·</span>
              <Link href={LINK_HREFS[item] ?? "#"} className="text-ink-muted hover:text-rausch">
                {item}
              </Link>
            </span>
          ))}
        </div>
      </div>

      <BrandReveal />
    </footer>
  );
}
