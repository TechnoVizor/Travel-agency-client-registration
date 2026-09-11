"use client";

import { useEffect, useState } from "react";
import { useTheme } from "next-themes";
import { useTranslations } from "next-intl";
import { Moon, Sun } from "lucide-react";
import { cn } from "@/lib/utils";

/**
 * Sun/Moon flip. `resolvedTheme` collapses "system" to the actual value, so
 * the first click always lands on the opposite of what's on screen. Renders
 * an inert placeholder until mounted — `resolvedTheme` is undefined on the
 * server and first client paint, and branching on it there would desync
 * hydration.
 */
export function ThemeToggle({ className }: { className?: string }) {
  const t = useTranslations("nav");
  const { resolvedTheme, setTheme } = useTheme();
  const [mounted, setMounted] = useState(false);

  // Canonical next-themes mount guard: `resolvedTheme` is undefined on the
  // server and first client paint, so the icon can't be chosen without a
  // hydration mismatch until we know we're on the client.
  // eslint-disable-next-line react-hooks/set-state-in-effect
  useEffect(() => setMounted(true), []);

  const isDark = resolvedTheme === "dark";

  return (
    <button
      type="button"
      aria-label={t("toggleTheme")}
      onClick={() => setTheme(isDark ? "light" : "dark")}
      className={cn(
        "relative inline-flex size-9 items-center justify-center rounded-full text-ink-muted transition-colors hover:bg-surface-soft hover:text-ink",
        className,
      )}
    >
      <Sun
        className={cn(
          "absolute size-[18px] transition-all duration-300 ease-out",
          mounted && !isDark
            ? "rotate-0 scale-100 opacity-100"
            : "-rotate-90 scale-75 opacity-0",
        )}
      />
      <Moon
        className={cn(
          "absolute size-[18px] transition-all duration-300 ease-out",
          mounted && isDark
            ? "rotate-0 scale-100 opacity-100"
            : "rotate-90 scale-75 opacity-0",
        )}
      />
    </button>
  );
}
