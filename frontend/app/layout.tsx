import type { Metadata } from "next";
import { Inter } from "next/font/google";
import "lenis/dist/lenis.css";
import "./globals.css";
import { SiteHeader } from "@/components/site/site-header";
import { SiteFooter } from "@/components/site/site-footer";
import { SmoothScroll } from "@/components/site/smooth-scroll";
import { Toaster } from "@/components/ui/sonner";
import { TooltipProvider } from "@/components/ui/tooltip";
import { WishlistProvider } from "@/lib/wishlist-context";
import { SearchDockProvider } from "@/lib/search-dock-context";

const inter = Inter({
  variable: "--font-inter",
  subsets: ["latin"],
  display: "swap",
});

export const metadata: Metadata = {
  title: {
    default: "Farhaven: small-group trips and tailor-made itineraries",
    template: "%s · Farhaven",
  },
  description:
    "Small-group trips and tailor-made itineraries, planned by travelers who've been there.",
};

export default function RootLayout({
  children,
}: Readonly<{ children: React.ReactNode }>) {
  return (
    <html lang="en" className={`${inter.variable} h-full`}>
      <body className="flex min-h-full flex-col bg-canvas font-sans text-ink">
        <TooltipProvider>
          <WishlistProvider>
            <SearchDockProvider>
              <SmoothScroll />
              <SiteHeader />
              <main className="flex-1 pt-16">{children}</main>
              <SiteFooter />
              <Toaster position="top-center" />
            </SearchDockProvider>
          </WishlistProvider>
        </TooltipProvider>
      </body>
    </html>
  );
}
