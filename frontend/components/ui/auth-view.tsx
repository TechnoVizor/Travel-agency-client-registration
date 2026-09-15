"use client";

import { useCallback, useState } from "react";
import { useSearchParams } from "next/navigation";
import { useTranslations } from "next-intl";
import { AuthPanel } from "@/components/ui/auth-panel";
import { LoginForm } from "@/components/forms/login-form";
import { RegisterForm } from "@/components/forms/register-form";
import { cn } from "@/lib/utils";

type Mode = "register" | "login";

const AUTH_PHOTO = "/auth-portrait.jpg";
const SHELL_MIN_HEIGHT = "clamp(660px, 86vh, 860px)";

/**
 * Suspense fallback for the auth routes: reserves the exact shell so the
 * footer never floats up to the top of an empty page while <AuthView>
 * (which reads useSearchParams) resolves.
 */
export function AuthShellFallback() {
  return (
    <div
      // grid-cols-1 (not bare "grid", which leaves an implicit auto-sized
      // track) matters here specifically: Tailwind's *-cols-N utilities
      // size tracks as minmax(0, 1fr), while a plain implicit column sizes
      // to its content's max-content width. The form side below has
      // max-w-[480px] - on mobile (no md:grid-cols-2 yet) that "auto" track
      // was winning and stretching the grid to 520px, pushing 130px of the
      // page off the right edge of the viewport.
      className="grid grid-cols-1 md:grid-cols-2"
      style={{ minHeight: SHELL_MIN_HEIGHT }}
      aria-hidden
    >
      <div className="hidden bg-surface-inverse md:block" />
      <div />
    </div>
  );
}

/**
 * One shell for both auth routes. `/register` and `/login` each render it
 * with their own initialMode, so the page is dimensionally identical. Both
 * forms stay mounted and stacked; the toggle crossfades between them and
 * keeps the URL honest via router.replace, with no full navigation.
 */
export function AuthView({ initialMode }: { initialMode: Mode }) {
  const t = useTranslations("forms");
  const [mode, setMode] = useState<Mode>(initialMode);
  const searchParams = useSearchParams();
  const defaultTour = searchParams.get("tour") ?? undefined;

  const switchTo = useCallback((next: Mode) => {
    setMode((current) => {
      if (current === next) return current;
      // Update the URL bar only. A real router navigation would remount
      // the page (separate /login and /register routes) and kill the slide.
      window.history.replaceState(
        null,
        "",
        next === "login" ? "/login" : "/register",
      );
      return next;
    });
  }, []);

  const tab = (value: Mode, label: string) => (
    <button
      type="button"
      onClick={() => switchTo(value)}
      aria-pressed={mode === value}
      className={cn(
        "relative z-10 rounded-full py-2 text-center transition-colors",
        mode === value ? "text-canvas" : "text-ink-muted hover:text-ink",
      )}
    >
      {label}
    </button>
  );

  return (
    <div
      className="grid grid-cols-1 md:grid-cols-2"
      style={{ minHeight: SHELL_MIN_HEIGHT }}
    >
      <AuthPanel
        photo={AUTH_PHOTO}
        alt={t("authAlt")}
        headline={[t("authHeadline1"), t("authHeadline2")]}
        caption={mode === "register" ? t("captionRegister") : t("captionLogin")}
      />

      <div className="flex flex-col justify-center px-5 py-16 md:px-10">
        <div className="mx-auto w-full max-w-[480px]">
          <div className="relative mb-8 grid grid-cols-2 rounded-full border border-hairline p-1 text-sm font-medium">
            <span
              aria-hidden
              className="absolute rounded-full bg-ink"
              style={{
                top: 4,
                bottom: 4,
                width: "calc(50% - 4px)",
                left: mode === "login" ? "calc(50% + 4px)" : 4,
                transitionProperty: "left",
                transitionDuration: "260ms",
                transitionTimingFunction: "cubic-bezier(0.2,0,0,1)",
              }}
            />
            {tab("register", t("tabRegister"))}
            {tab("login", t("tabLogin"))}
          </div>

          {/* The two forms sit side by side on a track that slides; only
              one is ever in view, so there's no overlap or double-render.
              minHeight fits the taller (register) form so the slide never
              clips it and the shell height never jumps. */}
          <div className="overflow-hidden" style={{ minHeight: 560 }}>
            <div
              className="flex transition-transform duration-300 ease-out motion-reduce:transition-none"
              style={{
                width: "200%",
                transform:
                  mode === "login" ? "translateX(-50%)" : "translateX(0)",
              }}
            >
              <div
                className={cn(
                  "w-1/2 shrink-0",
                  mode !== "register" && "pointer-events-none",
                )}
                aria-hidden={mode !== "register"}
              >
                <RegisterForm
                  defaultTour={defaultTour}
                  onSwitch={() => switchTo("login")}
                />
              </div>
              <div
                className={cn(
                  "w-1/2 shrink-0",
                  mode !== "login" && "pointer-events-none",
                )}
                aria-hidden={mode !== "login"}
              >
                <LoginForm onSwitch={() => switchTo("register")} />
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
