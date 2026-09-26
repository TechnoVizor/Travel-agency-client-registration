"use client";

import { Link } from "@/lib/i18n/navigation";
import { useTranslations } from "next-intl";
import { ArrowUp, Compass } from "lucide-react";
import { BrandReveal } from "@/components/site/brand-reveal";
import { NewsletterForm } from "@/components/forms/newsletter-form";
import { usePathname } from "@/lib/i18n/navigation";
import { scrollToTop } from "@/lib/lenis";

type FooterLinkItem = { label: string; href: string };
type FooterColumn = { title: string; links: FooterLinkItem[] };

// A footer link whose underline draws in from the left on hover, rather
// than just switching color, same restrained, no-bounce motion as the
// header's nav-item roll, so the two navigation systems read as one voice.
function FooterLink({ label, href }: FooterLinkItem) {
  return (
    <Link
      href={href}
      className="text-sm text-ink-body transition-colors hover:text-ink"
    >
      <span className="bg-[linear-gradient(currentColor,currentColor)] bg-[length:0%_1px] bg-left-bottom bg-no-repeat pb-px transition-[background-size] duration-300 ease-out hover:bg-[length:100%_1px]">
        {label}
      </span>
    </Link>
  );
}

// Faint compass-rose watermark anchored in the corner: quiet nod to the
// travel motif and the header's compass mark, without competing with the
// Farhaven wordmark that reveals lower in the footer.
function CompassMark() {
  return (
    <svg
      aria-hidden="true"
      viewBox="0 0 200 200"
      className="pointer-events-none absolute top-0 right-0 size-[26rem] text-ink/[0.035] md:-right-10"
    >
      <circle cx="100" cy="100" r="98" stroke="currentColor" strokeWidth="0.75" fill="none" />
      <circle cx="100" cy="100" r="72" stroke="currentColor" strokeWidth="0.75" fill="none" />
      <path
        d="M100 6 L108 92 L194 100 L108 108 L100 194 L92 108 L6 100 L92 92 Z"
        fill="currentColor"
      />
    </svg>
  );
}

export function SiteFooter() {
  const t = useTranslations("footer");
  const pathname = usePathname();
  const columns = t.raw("columns") as FooterColumn[];
  const legal = t.raw("legal") as FooterLinkItem[];
  return (
    <footer className="relative isolate overflow-clip border-t border-hairline bg-canvas">
      <div className="relative z-10 bg-canvas px-5 pt-16 pb-10 md:px-10 md:pt-20 lg:px-20">
        <CompassMark />

        <div className="grid gap-12 pb-14 lg:grid-cols-[1fr_1.6fr] lg:gap-8">
          <div className="flex max-w-xs flex-col gap-4">
            <Link
              href="/"
              onClick={(e) => {
                // Already on the home route: next/link would no-op on the
                // identical URL, leaving the click dead. Smooth-scroll to the
                // top instead, same as the "back to top" control.
                if (pathname === "/") {
                  e.preventDefault();
                  scrollToTop();
                }
              }}
              className="flex items-center gap-2.5"
            >
              <span className="flex size-9 items-center justify-center rounded-xl bg-rausch text-canvas">
                <Compass className="size-5" strokeWidth={2} />
              </span>
              <span className="text-lg font-bold tracking-tight text-ink">Farhaven</span>
            </Link>
            <p className="text-sm text-ink-body">{t("tagline")}</p>
            <div className="mt-2 max-w-xs">
              <h2 className="mb-1 text-sm font-semibold text-ink">{t("newsletterTitle")}</h2>
              <p className="mb-3 text-sm text-ink-body">{t("newsletterSubtitle")}</p>
              <NewsletterForm />
            </div>
          </div>

          <div className="grid gap-8 sm:grid-cols-3">
            {columns.map((col) => (
              <div key={col.title}>
                <h2 className="mb-4 text-sm font-semibold text-ink">{col.title}</h2>
                <ul className="grid gap-3">
                  {col.links.map((link) => (
                    <li key={link.href}>
                      <FooterLink label={link.label} href={link.href} />
                    </li>
                  ))}
                </ul>
              </div>
            ))}
          </div>
        </div>

        <p className="mb-6 max-w-3xl text-[13px] leading-relaxed text-ink-muted">{t("disclosure")}</p>

        <div className="flex flex-wrap items-center justify-between gap-4 border-t border-hairline pt-6">
          <div className="flex flex-wrap items-center gap-3 text-[13px] text-ink-muted">
            <span>{t("copyright")}</span>
            {legal.map((item) => (
              <span key={item.href} className="flex items-center gap-3">
                <span aria-hidden>·</span>
                <Link href={item.href} className="text-ink-muted hover:text-rausch">
                  {item.label}
                </Link>
              </span>
            ))}
          </div>

          <button
            type="button"
            onClick={scrollToTop}
            className="group flex items-center gap-2 rounded-full border border-hairline bg-popover px-4 py-2 text-[13px] font-medium text-ink-body shadow-float transition-colors hover:border-rausch/40 hover:text-rausch"
          >
            {t("backToTop")}
            <ArrowUp className="size-3.5 transition-transform duration-300 ease-out group-hover:-translate-y-0.5" />
          </button>
        </div>
      </div>

      <BrandReveal />
    </footer>
  );
}
