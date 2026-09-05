"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { useEffect, useLayoutEffect, useRef, useState } from "react";
import { Compass, Menu, X } from "lucide-react";
import { Button, buttonVariants } from "@/components/ui/button";
import { WhereField, WhenField, WhoField, SearchButton } from "@/components/home/search-fields";
import { AccountControls } from "@/components/site/account-controls";
import { useSearchDock } from "@/lib/search-dock-context";
import { useSession } from "@/lib/session";
import { cn } from "@/lib/utils";

const NAV = [
  { href: "/", label: "Home" },
  { href: "/destinations", label: "Destinations" },
  { href: "/journal", label: "Journal" },
  { href: "/about", label: "About" },
  { href: "/contact", label: "Contact" },
];

export function SiteHeader() {
  const pathname = usePathname();
  const { client, signOut } = useSession();
  const { docked } = useSearchDock();
  const [open, setOpen] = useState(false);
  const [scrolled, setScrolled] = useState(false);

  useEffect(() => {
    const onScroll = () => setScrolled(window.scrollY > 40);
    onScroll();
    window.addEventListener("scroll", onScroll, { passive: true });
    return () => window.removeEventListener("scroll", onScroll);
  }, []);

  // Past the threshold the bar shrinks into a centered floating pill; at rest
  // it's the plain full-width bar.
  const pill = scrolled && !open;
  // On the home page, once the hero search bar scrolls out of view it fades
  // there and grows in here instead, as a second row attached directly
  // under the nav row, so the two read as one two-tier pill rather than two
  // separate floating pieces.
  const isHome = pathname === "/";
  const showSearch = docked && isHome && !open;

  // Once merged, scrolling another COLLAPSE_DISTANCE past the point where
  // docking happened folds the whole pill away into a small globe tab
  // pinned to the right edge — a second, further stage of the same scroll
  // gesture rather than a separate trigger.
  const COLLAPSE_DISTANCE = 160;
  const [collapsed, setCollapsed] = useState(false);
  const [menuOpen, setMenuOpen] = useState(false);
  const dockScrollRef = useRef<number | null>(null);

  useEffect(() => {
    if (showSearch) {
      if (dockScrollRef.current === null) dockScrollRef.current = window.scrollY;
    } else {
      dockScrollRef.current = null;
      setCollapsed(false);
      setMenuOpen(false);
    }
  }, [showSearch]);

  useEffect(() => {
    const onScroll = () => {
      if (dockScrollRef.current === null) return;
      setCollapsed(window.scrollY > dockScrollRef.current + COLLAPSE_DISTANCE);
    };
    window.addEventListener("scroll", onScroll, { passive: true });
    return () => window.removeEventListener("scroll", onScroll);
  }, []);

  useEffect(() => {
    if (!collapsed) setMenuOpen(false);
  }, [collapsed]);

  useEffect(() => {
    if (!menuOpen) return;
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") setMenuOpen(false);
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [menuOpen]);

  // A brief window where the pill goes gooey (SVG blur+contrast, the
  // classic metaball trick) right as the second row grows in or collapses
  // away, so the two rows genuinely look like one liquid shape folding into
  // itself rather than a row just fading/sliding.
  const [gooey, setGooey] = useState(false);
  const mountedRef = useRef(false);
  useEffect(() => {
    if (!mountedRef.current) {
      mountedRef.current = true;
      return;
    }
    setGooey(true);
    const t = setTimeout(() => setGooey(false), 550);
    return () => clearTimeout(t);
  }, [showSearch]);

  // justify-content can't be transitioned, and per-element transforms turned
  // out fragile (large shifts could visually cross logo/nav/account over one
  // another). Simpler and robust: shrink the pill itself to hug its content
  // width once merged, so justify-between has no slack left to distribute
  // and the three groups end up sitting close together on their own, with
  // an ordinary (and fully animatable) width transition doing the work.
  const rowRef = useRef<HTMLDivElement>(null);
  const logoRef = useRef<HTMLAnchorElement>(null);
  const navRef = useRef<HTMLElement>(null);
  const acctRef = useRef<HTMLDivElement>(null);
  const [pillWidth, setPillWidth] = useState<number | undefined>(undefined);

  useLayoutEffect(() => {
    const row = rowRef.current;
    const logo = logoRef.current;
    const nav = navRef.current;
    const acct = acctRef.current;
    if (!showSearch || !row || !logo || !nav || !acct) {
      setPillWidth(undefined);
      return;
    }
    const GAP = 32; // matches the row's own gap-8
    const rowStyle = getComputedStyle(row);
    const contentWidth =
      logo.getBoundingClientRect().width +
      GAP +
      nav.getBoundingClientRect().width +
      GAP +
      acct.getBoundingClientRect().width;
    setPillWidth(contentWidth + parseFloat(rowStyle.paddingLeft) + parseFloat(rowStyle.paddingRight));
  }, [showSearch]);

  return (
    <header className="fixed inset-x-0 top-0 z-30 flex justify-center">
      <svg aria-hidden className="absolute size-0">
        <defs>
          <filter id="header-goo">
            <feGaussianBlur in="SourceGraphic" stdDeviation="7" result="blur" />
            <feColorMatrix
              in="blur"
              mode="matrix"
              values="1 0 0 0 0  0 1 0 0 0  0 0 1 0 0  0 0 0 22 -9"
              result="goo"
            />
            <feBlend in="SourceGraphic" in2="goo" />
          </filter>
        </defs>
      </svg>
      <div
        style={{
          ...(gooey ? { filter: "url(#header-goo)" } : undefined),
          ...(pillWidth !== undefined ? { width: pillWidth } : undefined),
        }}
        className={cn(
          "bg-canvas/95 transition-all duration-300 ease-out",
          pillWidth === undefined && "w-full",
          pill && "mt-3 w-[min(96%,76rem)] rounded-full shadow-float",
          // Slides straight up off the top of the screen as the globe tab
          // takes over, rather than just vanishing in place.
          collapsed && "pointer-events-none -translate-y-full opacity-0",
        )}
      >
        <div
          ref={rowRef}
          className={cn(
            "flex min-h-16 items-center justify-between gap-8 px-5 transition-all duration-300 ease-out md:px-10 lg:px-20",
            pill && "px-4 md:px-6 lg:px-6",
            // Shorter once the second row is attached, so the two rows
            // together read as one compact capsule instead of stacking two
            // full-height bars.
            showSearch && "min-h-14",
          )}
        >
          <Link ref={logoRef} href="/" className="flex items-center gap-2.5">
            <span className="flex size-9 items-center justify-center rounded-xl bg-rausch text-white">
              <Compass className="size-5" strokeWidth={2} />
            </span>
            <span className="text-xl font-bold tracking-tight text-ink">Farhaven</span>
          </Link>

          <nav ref={navRef} className="hidden items-center gap-1 md:flex">
            {NAV.map((item) => {
              const active =
                item.href === "/" ? pathname === "/" : pathname.startsWith(item.href);
              return (
                <Link
                  key={item.href}
                  href={item.href}
                  className="group px-2.5 py-2 text-sm transition-colors"
                >
                  {/* vertical roll: two stacked copies of the label, the
                      hovered/rausch copy slides up into view on hover */}
                  <span className="block h-5 overflow-hidden">
                    <span
                      className={cn(
                        "flex flex-col leading-5 transition-transform duration-300 ease-out group-hover:-translate-y-1/2",
                        active ? "font-semibold" : "font-medium",
                      )}
                    >
                      <span className={active ? "text-rausch" : "text-ink-muted"}>
                        {item.label}
                      </span>
                      <span className="text-rausch">{item.label}</span>
                    </span>
                  </span>
                </Link>
              );
            })}
          </nav>

          <div ref={acctRef} className="hidden md:flex">
            <AccountControls client={client} signOut={signOut} className="items-center" />
          </div>

          <button
            type="button"
            className="relative inline-flex size-10 items-center justify-center rounded-full text-ink md:hidden"
            aria-label="Toggle menu"
            aria-expanded={open}
            onClick={() => setOpen((v) => !v)}
          >
            <Menu
              className={cn(
                "absolute size-5 transition-all duration-300 ease-out",
                open ? "rotate-90 scale-75 opacity-0" : "rotate-0 scale-100 opacity-100",
              )}
            />
            <X
              className={cn(
                "absolute size-5 transition-all duration-300 ease-out",
                open ? "rotate-0 scale-100 opacity-100" : "-rotate-90 scale-75 opacity-0",
              )}
            />
          </button>
        </div>

        {/* Second tier the header grows to absorb the hero search bar into,
            once it's docked: a CSS-grid 0fr/1fr row-size transition, so the
            row genuinely animates open/closed (not just fades) and the pill
            around it grows with it as one continuous shape. */}
        <div
          className={cn(
            "hidden grid-rows-[0fr] transition-[grid-template-rows] duration-500 ease-out md:grid",
            showSearch && "grid-rows-[1fr]",
          )}
        >
          <div className="overflow-hidden">
            <div className="flex items-center justify-center gap-1 px-4 pt-1 pb-3">
              <WhereField compact />
              <WhenField compact />
              <WhoField compact />
              <SearchButton compact />
            </div>
          </div>
        </div>

        {open && (
          <div className="border-t border-hairline bg-canvas px-5 py-4 md:hidden">
            <nav className="flex flex-col gap-1">
              {NAV.map((item) => (
                <Link
                  key={item.href}
                  href={item.href}
                  onClick={() => setOpen(false)}
                  className="rounded-md px-2 py-2 text-sm font-medium text-ink-body hover:bg-surface-soft"
                >
                  {item.label}
                </Link>
              ))}
            </nav>
            <div className="mt-3 flex gap-3">
              {client ? (
                <Button variant="outline" className="flex-1" onClick={signOut}>
                  Sign out
                </Button>
              ) : (
                <>
                  <Link
                    href="/login"
                    onClick={() => setOpen(false)}
                    className={cn(buttonVariants({ variant: "outline" }), "flex-1")}
                  >
                    Log in
                  </Link>
                  <Link
                    href="/register"
                    onClick={() => setOpen(false)}
                    className={cn(buttonVariants(), "flex-1")}
                  >
                    Register
                  </Link>
                </>
              )}
            </div>
          </div>
        )}
      </div>

      {/* Globe bookmark: grows in from the right edge on the same timing as
          the pill fades away, so the two read as one shape handing off
          rather than an unrelated element appearing. Click expands a flyout
          menu in place — no scrolling, the page position doesn't move. */}
      {menuOpen && (
        <div className="fixed inset-0 z-20" onClick={() => setMenuOpen(false)} />
      )}
      <button
        type="button"
        onClick={() => setMenuOpen((v) => !v)}
        aria-label="Open menu"
        aria-expanded={menuOpen}
        className={cn(
          "fixed right-0 top-1/2 z-30 flex size-14 -translate-y-1/2 items-center justify-center rounded-l-full bg-rausch text-white shadow-float transition-all duration-300 ease-out hover:bg-rausch-active",
          collapsed
            ? "translate-x-0 scale-100 opacity-100"
            : "pointer-events-none translate-x-16 scale-75 opacity-0",
        )}
      >
        <Compass className="size-6" strokeWidth={2} />
      </button>

      <div
        className={cn(
          "fixed right-4 top-1/2 z-30 w-72 origin-right -translate-y-1/2 rounded-2xl border border-hairline bg-white p-3 shadow-float transition-all duration-200 ease-out",
          menuOpen && collapsed
            ? "translate-x-0 scale-100 opacity-100"
            : "pointer-events-none translate-x-4 scale-95 opacity-0",
        )}
      >
        <nav className="flex flex-col gap-0.5 border-b border-hairline-soft pb-2">
          {NAV.map((item) => {
            const active =
              item.href === "/" ? pathname === "/" : pathname.startsWith(item.href);
            return (
              <Link
                key={item.href}
                href={item.href}
                onClick={() => setMenuOpen(false)}
                className={cn(
                  "rounded-lg px-3 py-2 text-sm",
                  active ? "font-semibold text-rausch" : "text-ink-body hover:bg-surface-soft",
                )}
              >
                {item.label}
              </Link>
            );
          })}
        </nav>
        <div className="flex flex-wrap items-center justify-center gap-1 border-b border-hairline-soft py-2">
          <WhereField compact />
          <WhenField compact />
          <WhoField compact />
          <SearchButton compact />
        </div>
        <div className="pt-2">
          <AccountControls client={client} signOut={signOut} className="flex-col items-stretch" />
        </div>
      </div>
    </header>
  );
}
