"use client";

import Link from "next/link";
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
import { Dock, DockIcon } from "@/components/magicui/dock";
import { scrollToTop } from "@/lib/lenis";
import type { Client } from "@/lib/types";
import { cn } from "@/lib/utils";

const ITEMS = [
  { href: "/", label: "Home", Icon: Home },
  { href: "/destinations", label: "Destinations", Icon: MapIcon },
  { href: "/journal", label: "Journal", Icon: Newspaper },
  { href: "/about", label: "About", Icon: Info },
  { href: "/contact", label: "Contact", Icon: Mail },
];

function isActive(pathname: string, href: string) {
  return href === "/" ? pathname === "/" : pathname.startsWith(href);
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
        className={cn(
          "pointer-events-auto mt-0 border-hairline bg-canvas/90 shadow-float",
          !open && "pointer-events-none",
        )}
      >
        {ITEMS.map(({ href, label, Icon }) => {
          const active = isActive(pathname, href);
          return (
            <DockIcon key={href} className="relative">
              <Link
                href={href}
                aria-label={label}
                tabIndex={open ? 0 : -1}
                className={cn(
                  "absolute inset-0 flex items-center justify-center transition-colors",
                  active ? "text-ink" : "text-ink-muted hover:text-ink",
                )}
              >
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
          <button
            type="button"
            onClick={scrollToTop}
            aria-label="Search"
            tabIndex={open ? 0 : -1}
            className="absolute inset-0 flex items-center justify-center text-ink-muted transition-colors hover:text-ink"
          >
            <Search className="size-3/5" strokeWidth={1.75} />
          </button>
        </DockIcon>

        <DockIcon className="relative">
          <Link
            href={client ? "/profile" : "/login"}
            aria-label={client ? "Profile" : "Log in"}
            tabIndex={open ? 0 : -1}
            className={cn(
              "absolute inset-0 flex items-center justify-center transition-colors",
              isActive(pathname, client ? "/profile" : "/login")
                ? "text-ink"
                : "text-ink-muted hover:text-ink",
            )}
          >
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
