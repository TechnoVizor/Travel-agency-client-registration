"use client";

import { Link } from "@/i18n/navigation";
import { useTranslations } from "next-intl";
import { ArrowUp, Compass } from "lucide-react";
import { BrandReveal } from "@/components/site/brand-reveal";
import { NewsletterForm } from "@/components/forms/newsletter-form";
import { Tooltip } from "@/components/ui/tooltip";
import { usePathname } from "@/i18n/navigation";
import { scrollToTop } from "@/lib/lenis";

type FooterColumn = { title: string; links: string[] };

// Inline brand glyphs, lucide has no X icon and drops brand marks between
// versions, so keep them local. 24-grid, fill: currentColor.
const SOCIAL_ICON: Record<string, string> = {
  Instagram:
    "M12 2.2c3.2 0 3.6 0 4.85.07 1.17.05 1.8.25 2.23.42.56.22.96.48 1.38.9.42.42.68.82.9 1.38.17.42.37 1.06.42 2.23.06 1.25.07 1.63.07 4.8s0 3.55-.07 4.8c-.05 1.17-.25 1.8-.42 2.23-.22.56-.48.96-.9 1.38-.42.42-.82.68-1.38.9-.42.17-1.06.37-2.23.42-1.25.06-1.63.07-4.85.07s-3.6 0-4.85-.07c-1.17-.05-1.8-.25-2.23-.42a3.7 3.7 0 0 1-1.38-.9 3.7 3.7 0 0 1-.9-1.38c-.17-.42-.37-1.06-.42-2.23C2.2 15.55 2.2 15.17 2.2 12s0-3.55.07-4.8c.05-1.17.25-1.81.42-2.23.22-.56.48-.96.9-1.38.42-.42.82-.68 1.38-.9.42-.17 1.06-.37 2.23-.42C8.45 2.2 8.83 2.2 12 2.2Zm0 1.8c-3.12 0-3.49.01-4.72.07-.9.04-1.38.19-1.71.32-.43.17-.74.37-1.06.69-.32.32-.52.63-.69 1.06-.13.33-.28.82-.32 1.71-.06 1.23-.07 1.6-.07 4.72s.01 3.49.07 4.72c.04.9.19 1.38.32 1.71.17.43.37.74.69 1.06.32.32.63.52 1.06.69.33.13.82.28 1.71.32 1.23.06 1.6.07 4.72.07s3.49-.01 4.72-.07c.9-.04 1.38-.19 1.71-.32.43-.17.74-.37 1.06-.69.32-.32.52-.63.69-1.06.13-.33.28-.82.32-1.71.06-1.23.07-1.6.07-4.72s-.01-3.49-.07-4.72c-.04-.9-.19-1.38-.32-1.71a2.85 2.85 0 0 0-.69-1.06 2.85 2.85 0 0 0-1.06-.69c-.33-.13-.82-.28-1.71-.32C15.49 4.01 15.12 4 12 4Zm0 3.06a4.94 4.94 0 1 1 0 9.88 4.94 4.94 0 0 1 0-9.88Zm0 1.8a3.14 3.14 0 1 0 0 6.28 3.14 3.14 0 0 0 0-6.28Zm5.16-2.02a1.16 1.16 0 1 1 0 2.31 1.16 1.16 0 0 1 0-2.31Z",
  X: "M18.24 2.25h3.31l-7.23 8.26 8.5 11.24h-6.66l-5.21-6.82L4.99 21.75H1.68l7.73-8.83L1.25 2.25h6.83l4.71 6.23 5.45-6.23Zm-1.16 17.52h1.83L7.08 4.13H5.12l11.96 15.64Z",
  LinkedIn:
    "M6.94 5A1.94 1.94 0 1 1 3.06 5a1.94 1.94 0 0 1 3.88 0ZM3.34 8.34h3.24V21H3.34V8.34ZM9.36 8.34h3.11v1.73h.04c.43-.82 1.49-1.69 3.07-1.69 3.29 0 3.9 2.16 3.9 4.98V21h-3.24v-5.63c0-1.34-.02-3.07-1.87-3.07-1.87 0-2.16 1.46-2.16 2.97V21H9.36V8.34Z",
};

const SOCIALS = [
  { key: "Instagram", label: "Instagram", href: "https://instagram.com" },
  { key: "X", label: "X", href: "https://x.com" },
  { key: "LinkedIn", label: "LinkedIn", href: "https://linkedin.com" },
];

function SocialIcon({ path }: { path: string }) {
  return (
    <svg viewBox="0 0 24 24" fill="currentColor" className="size-4" aria-hidden>
      <path d={path} />
    </svg>
  );
}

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
// than just switching color, same restrained, no-bounce motion as the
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
  const legal = t.raw("legal") as string[];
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
            <div className="-ml-1.5 flex gap-1">
              {SOCIALS.map(({ key, label, href }) => (
                <Tooltip key={key} label={label} side="top">
                  <a
                    href={href}
                    target="_blank"
                    rel="noreferrer"
                    aria-label={label}
                    className="flex size-8 items-center justify-center rounded-lg text-ink-muted transition-colors hover:bg-surface-soft hover:text-ink"
                  >
                    <SocialIcon path={SOCIAL_ICON[key]} />
                  </a>
                </Tooltip>
              ))}
            </div>
            <div className="mt-2 max-w-xs">
              <h4 className="mb-1 text-sm font-semibold text-ink">{t("newsletterTitle")}</h4>
              <p className="mb-3 text-sm text-ink-body">{t("newsletterSubtitle")}</p>
              <NewsletterForm />
            </div>
          </div>

          <div className="grid gap-8 sm:grid-cols-3">
            {columns.map((col) => (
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
            <span>{t("copyright")}</span>
            {legal.map((item) => (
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
