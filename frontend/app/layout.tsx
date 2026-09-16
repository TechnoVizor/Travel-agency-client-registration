import type { Metadata, Viewport } from "next";
import "lenis/dist/lenis.css";
import "./globals.css";

// The real <html>/<body> and all chrome live in app/[locale]/layout.tsx so
// they can read the resolved locale. This root only exists because Next
// requires a top-level layout; it just passes children straight through.
export const metadata: Metadata = {
  metadataBase: new URL(
    process.env.NEXT_PUBLIC_SITE_URL ?? "http://localhost:3000",
  ),
};

// Without an explicit theme-color, mobile browsers tint their own address
// bar/status bar chrome by sampling the page's background at the top - so a
// translucent overlay (the mobile nav dropdown) got picked up and blended in,
// making the browser's own chrome flicker to whatever color the menu's
// backdrop-blur happened to render, rather than a clean, deliberate tint.
// Pinning it here to the site's actual canvas token (theme-provider.tsx's
// ThemeColorSync keeps it in sync with the light/dark toggle) decouples the
// two entirely. viewportFit "cover" lets the header paint edge-to-edge under
// a notch/status bar instead of leaving a gap there.
export const viewport: Viewport = {
  themeColor: "#ffffff",
  viewportFit: "cover",
};

export default function RootLayout({
  children,
}: Readonly<{ children: React.ReactNode }>) {
  return children;
}
