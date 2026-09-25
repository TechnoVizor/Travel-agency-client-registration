import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { Inter } from "next/font/google";
import Script from "next/script";
import { NextIntlClientProvider, hasLocale } from "next-intl";
import { setRequestLocale, getMessages } from "next-intl/server";
import { routing } from "@/lib/i18n/routing";
import { SITE_NAME } from "@/lib/seo";
import { OrganizationJsonLd } from "@/components/seo/json-ld";
import { Analytics } from "@/components/site/analytics";
import { ThemeProvider } from "@/components/site/theme-provider";
import { SiteHeader } from "@/components/site/site-header";
import { SiteFooter } from "@/components/site/site-footer";
import { SmoothScroll } from "@/components/site/smooth-scroll";
import { LazyToaster } from "@/components/ui/lazy-toaster";
import { TooltipProvider } from "@/components/ui/tooltip";
import { WishlistProvider } from "@/lib/wishlist-context";
import { SearchDockProvider } from "@/lib/search-dock-context";

const inter = Inter({
  variable: "--font-inter",
  // cyrillic covers Russian.
  subsets: ["latin", "cyrillic"],
  display: "swap",
});

// latin-ext covers Latvian's extended diacritics. A separate, non-preloaded
// instance: the @font-face unicode-range makes the browser fetch it only when a
// page actually contains those glyphs, instead of every locale preloading ~49KB
// it never uses. Chained after --font-inter in globals.css.
const interExt = Inter({
  variable: "--font-inter-ext",
  subsets: ["latin-ext"],
  display: "swap",
  preload: false,
});

export function generateStaticParams() {
  return routing.locales.map((locale) => ({ locale }));
}

export async function generateMetadata({
  params,
}: {
  params: Promise<{ locale: string }>;
}): Promise<Metadata> {
  const { locale } = await params;
  const messages = (await getMessages({ locale })) as {
    seo?: { siteTitle?: string; siteDescription?: string };
  };
  const title =
    messages.seo?.siteTitle ??
    "Farhaven: small-group trips and tailor-made itineraries";
  const description =
    messages.seo?.siteDescription ??
    "Small-group trips and tailor-made itineraries, planned by travelers who've been there.";
  return {
    title: { default: title, template: `%s · ${SITE_NAME}` },
    description,
    openGraph: {
      title,
      description,
      siteName: SITE_NAME,
      type: "website",
      images: ["/tours/bali-1.jpg"],
    },
    twitter: { card: "summary_large_image", title, description },
  };
}

export default async function LocaleLayout({
  children,
  params,
}: {
  children: React.ReactNode;
  params: Promise<{ locale: string }>;
}) {
  const { locale } = await params;
  if (!hasLocale(routing.locales, locale)) notFound();
  setRequestLocale(locale);

  return (
    <html
      lang={locale}
      className={`${inter.variable} ${interExt.variable} h-full`}
      suppressHydrationWarning
    >
      <body className="flex min-h-full flex-col bg-canvas font-sans text-ink">
        {/* Consent-management banner (categories/copy managed in the CookieYes
            dashboard, not in-repo). beforeInteractive so it loads ahead of any
            future third-party script this site adds - see CLAUDE.md. */}
        <Script
          id="cookieyes"
          strategy="beforeInteractive"
          src="https://cdn-cookieyes.com/client_data/e3a6e00bf53926cc5afe272f28b1af18/script.js"
        />
        <OrganizationJsonLd />
        {/* Google Analytics: prod build only, and only after the Analytics
            consent above (see components/site/analytics.tsx). */}
        <Analytics />
        <ThemeProvider>
          <NextIntlClientProvider>
            <TooltipProvider>
              <WishlistProvider>
                <SearchDockProvider>
                  <SmoothScroll />
                  <SiteHeader />
                  <main className="flex-1 pt-16">{children}</main>
                  <SiteFooter />
                  <LazyToaster />
                </SearchDockProvider>
              </WishlistProvider>
            </TooltipProvider>
          </NextIntlClientProvider>
        </ThemeProvider>
      </body>
    </html>
  );
}
