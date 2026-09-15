"use client";

import { ThemeProvider as NextThemesProvider } from "next-themes";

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
      {children}
    </NextThemesProvider>
  );
}
