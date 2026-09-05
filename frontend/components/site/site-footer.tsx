"use client";

import Link from "next/link";
import { ArrowUp, Compass } from "lucide-react";
import { BrandReveal } from "@/components/site/brand-reveal";
import { FOOTER_COLUMNS } from "@/lib/seed-data";
import { scrollToTop } from "@/lib/lenis";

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

// A footer link whose underline draws in from the left on hover, rather
// than just switching color — same restrained, no-bounce motion as the
// header's nav-item roll, so the two navigation systems read as one voice.
function FooterLink({ label }: { label: string }) {
  return (
    <Link
      href={LINK_HREFS[label] ?? "#"}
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
      className="pointer-events-none absolute -top-16 right-0 size-[26rem] text-ink/[0.035] md:-top-24 md:-right-10"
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
  return (
    <footer className="relative isolate overflow-clip border-t border-hairline bg-canvas">
      <div className="relative z-10 bg-canvas px-5 pt-16 pb-10 md:px-10 md:pt-20 lg:px-20">
        <CompassMark />

        <div className="grid gap-12 pb-14 lg:grid-cols-[1fr_1.6fr] lg:gap-8">
          <div className="flex max-w-xs flex-col gap-4">
            <Link href="/" className="flex items-center gap-2.5">
              <span className="flex size-9 items-center justify-center rounded-xl bg-rausch text-white">
                <Compass className="size-5" strokeWidth={2} />
              </span>
              <span className="text-lg font-bold tracking-tight text-ink">Farhaven</span>
            </Link>
            <p className="text-sm text-ink-body">
              Small-group trips and tailor-made itineraries, planned by travelers who&rsquo;ve
              been there.
            </p>
          </div>

          <div className="grid gap-8 sm:grid-cols-3">
            {FOOTER_COLUMNS.map((col) => (
              <div key={col.title}>
                <h4 className="mb-4 text-sm font-semibold text-ink">{col.title}</h4>
                <ul className="grid gap-3">
                  {col.links.map((link) => (
                    <li key={link}>
                      <FooterLink label={link} />
                    </li>
                  ))}
                </ul>
              </div>
            ))}
          </div>
        </div>

        <div className="flex flex-wrap items-center justify-between gap-4 border-t border-hairline pt-6">
          <div className="flex flex-wrap items-center gap-3 text-[13px] text-ink-muted">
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

          <button
            type="button"
            onClick={scrollToTop}
            className="group flex items-center gap-2 rounded-full border border-hairline bg-white px-4 py-2 text-[13px] font-medium text-ink-body shadow-float transition-colors hover:border-rausch/40 hover:text-rausch"
          >
            Back to top
            <ArrowUp className="size-3.5 transition-transform duration-300 ease-out group-hover:-translate-y-0.5" />
          </button>
        </div>
      </div>

      <BrandReveal />
    </footer>
  );
}
