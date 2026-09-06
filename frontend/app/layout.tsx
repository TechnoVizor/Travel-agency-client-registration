import type { Metadata } from "next";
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

export default function RootLayout({
  children,
}: Readonly<{ children: React.ReactNode }>) {
  return children;
}
