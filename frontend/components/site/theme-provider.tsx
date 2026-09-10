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
      defaultTheme="system"
      enableSystem
      disableTransitionOnChange
      storageKey="farhaven.theme"
    >
      {children}
    </NextThemesProvider>
  );
}
