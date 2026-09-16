"use client";

import { useEffect, useState } from "react";
import { Link } from "@/lib/i18n/navigation";
import {
  Home,
  Info,
  LogIn,
  Mail,
  Map as MapIcon,
  Newspaper,
  Search,
  User,
} from "lucide-react";
import { useTranslations } from "next-intl";
import { Dock, DockIcon } from "@/components/magicui/dock";
import { scrollToTop } from "@/lib/lenis";
import type { Client } from "@/lib/types";
import { cn } from "@/lib/utils";

const ITEMS = [
  { href: "/", key: "home", Icon: Home },
  { href: "/destinations", key: "destinations", Icon: MapIcon },
  { href: "/journal", key: "journal", Icon: Newspaper },
  { href: "/about", key: "about", Icon: Info },
  { href: "/contact", key: "contact", Icon: Mail },
] as const;

function isActive(pathname: string, href: string) {
  return href === "/" ? pathname === "/" : pathname.startsWith(href);
}

// The vendored Dock (magicui/dock.tsx) drives its proximity magnification
// from a mouseX motion value that's only ever updated on mousemove and only
// ever reset on mouseleave. A tap on a touch device fires the compatibility
// mousemove (setting it to the tapped icon's position) but never a
// mouseleave - there's no pointer to leave - so the icon nearest that tap
// stayed magnified permanently afterward, including on whatever page the
// tap navigated to (the dock lives in the persistent header, so it isn't
// remounted by the navigation). Magnification only ever made sense for a
// real hovering pointer anyway; (hover: hover) and (pointer: fine) is the
// standard way to ask for exactly that, rather than guessing from viewport
// width (a touchscreen laptop should still get it, a mouse-less tablet
// shouldn't). Not editing dock.tsx itself for this - see its own header
// comment on staying close to upstream.
function useCanHover() {
  const [canHover, setCanHover] = useState(false);
  useEffect(() => {
    const mq = window.matchMedia("(hover: hover) and (pointer: fine)");
    const update = () => setCanHover(mq.matches);
    update();
    mq.addEventListener("change", update);
    return () => mq.removeEventListener("change", update);
  }, []);
  return canHover;
}

// CSS-only label above a dock icon. The Magic UI DockIcon sizes its inner
// element with a live width/height, which makes base-ui's Tooltip anchoring
// unreliable here; group-hover on the fixed dock layout is simpler and just
// as good.
function DockLabel({ text }: { text: string }) {
  return (
    <span className="pointer-events-none absolute -top-10 left-1/2 -translate-x-1/2 scale-90 whitespace-nowrap rounded-md bg-ink px-2 py-1 text-xs font-medium text-canvas opacity-0 shadow-float transition-all duration-150 ease-out group-hover:scale-100 group-hover:opacity-100 group-focus-visible:scale-100 group-focus-visible:opacity-100">
      {text}
    </span>
  );
}

/**
 * The bottom dock that takes over once the top header has scrolled fully
 * away. macOS-style proximity magnification (Magic UI's Dock), slid up
 * from the bottom edge on `open`.
 */
export function SiteDock({
  open,
  pathname,
  client,
}: {
  open: boolean;
  pathname: string;
  client: Client | null;
}) {
  const t = useTranslations("nav");
  const accountLabel = client ? t("profile") : t("logIn");
  const canHover = useCanHover();
  return (
    <div
      className="pointer-events-none fixed inset-x-0 bottom-6 z-40 flex justify-center transition-all duration-300 ease-out"
      style={{
        transform: open ? "translateY(0)" : "translateY(calc(100% + 2.5rem))",
        opacity: open ? 1 : 0,
      }}
      aria-hidden={!open}
    >
      <Dock
        direction="middle"
        iconSize={44}
        iconMagnification={76}
        iconDistance={170}
        disableMagnification={!canHover}
        className={cn(
          "pointer-events-auto mt-0 border-hairline bg-canvas/90 shadow-float",
          !open && "pointer-events-none",
        )}
      >
        {ITEMS.map(({ href, key, Icon }) => {
          const label = t(key);
          const active = isActive(pathname, href);
          return (
            <DockIcon key={href} className="relative">
              <Link
                href={href}
                aria-label={label}
                tabIndex={open ? 0 : -1}
                className={cn(
                  "group absolute inset-0 flex items-center justify-center transition-colors",
                  active ? "text-ink" : "text-ink-muted hover:text-ink",
                )}
              >
                <DockLabel text={label} />
                <Icon className="size-3/5" strokeWidth={1.75} />
                {active && (
                  <span className="absolute bottom-1 left-1/2 size-1 -translate-x-1/2 rounded-full bg-rausch" />
                )}
              </Link>
            </DockIcon>
          );
        })}

        <div className="mx-1 h-7 w-px shrink-0 bg-hairline" />

        <DockIcon className="relative">
          {pathname === "/" ? (
            <button
              type="button"
              onClick={scrollToTop}
              aria-label={t("backToSearch")}
              tabIndex={open ? 0 : -1}
              className="group absolute inset-0 flex items-center justify-center text-ink-muted transition-colors hover:text-ink"
            >
              <DockLabel text={t("backToSearch")} />
              <Search className="size-3/5" strokeWidth={1.75} />
            </button>
          ) : (
            // The search bar only lives on the home page's hero - scrollToTop
            // here would just scroll whatever page you're already on, never
            // taking you anywhere near a search bar. Navigate home instead;
            // client-side routing already scrolls the new page to the top.
            <Link
              href="/"
              aria-label={t("backToSearch")}
              tabIndex={open ? 0 : -1}
              className="group absolute inset-0 flex items-center justify-center text-ink-muted transition-colors hover:text-ink"
            >
              <DockLabel text={t("backToSearch")} />
              <Search className="size-3/5" strokeWidth={1.75} />
            </Link>
          )}
        </DockIcon>

        <DockIcon className="relative">
          <Link
            href={client ? "/profile" : "/login"}
            aria-label={accountLabel}
            tabIndex={open ? 0 : -1}
            className={cn(
              "group absolute inset-0 flex items-center justify-center transition-colors",
              isActive(pathname, client ? "/profile" : "/login")
                ? "text-ink"
                : "text-ink-muted hover:text-ink",
            )}
          >
            <DockLabel text={accountLabel} />
            {client?.avatarUrl ? (
              // eslint-disable-next-line @next/next/no-img-element
              <img
                src={client.avatarUrl}
                alt=""
                className="size-3/4 rounded-full object-cover"
              />
            ) : client ? (
              <User className="size-3/5" strokeWidth={1.75} />
            ) : (
              <LogIn className="size-3/5" strokeWidth={1.75} />
            )}
          </Link>
        </DockIcon>
      </Dock>
    </div>
  );
}
