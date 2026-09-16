"use client";

import { useEffect } from "react";
import { ThemeProvider as NextThemesProvider, useTheme } from "next-themes";

// Matches --canvas in globals.css (light :root / .dark overrides).
const THEME_COLOR = { light: "#ffffff", dark: "#0b0b0c" } as const;

/**
 * Keeps the browser-chrome tint (<meta name="theme-color">, set statically
 * in app/layout.tsx's `viewport` export) matching the site's own light/dark
 * toggle rather than the OS preference the static tag alone reflects -
 * otherwise a visitor who flips to dark here still gets a light address
 * bar. Runs after mount/theme change only; the static tag already covers
 * first paint, so there's nothing to do before hydration.
 */
function ThemeColorSync() {
  const { resolvedTheme } = useTheme();
  useEffect(() => {
    if (resolvedTheme !== "light" && resolvedTheme !== "dark") return;
    document
      .querySelector('meta[name="theme-color"]')
      ?.setAttribute("content", THEME_COLOR[resolvedTheme]);
  }, [resolvedTheme]);
  return null;
}

/**
 * Client wrapper so the Server Component layout can still render <html>.
 * next-themes injects its own pre-hydration script (no theme flash) and
 * toggles `class="dark"` on <html>, which `@custom-variant dark` in
 * globals.css keys off. The Toaster (components/ui/sonner.tsx) already
 * reads `useTheme()` from here.
 */
export function ThemeProvider({ children }: { children: React.ReactNode }) {
  return (
    <NextThemesProvider
      attribute="class"
      // The toggle (theme-toggle.tsx) only ever calls setTheme("light" |
      // "dark") - there's no "system" option in the UI - so enableSystem
      // just meant a first-time visitor's OS/browser dark-mode preference
      // silently decided the site's default, with no toggle for it visible
      // anywhere. Every visitor now starts on the same light default until
      // they explicitly flip it.
      defaultTheme="light"
      disableTransitionOnChange
      storageKey="farhaven.theme"
    >
      <ThemeColorSync />
      {children}
    </NextThemesProvider>
  );
}
