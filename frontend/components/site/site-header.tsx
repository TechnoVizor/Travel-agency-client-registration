"use client";

import { Link, usePathname } from "@/lib/i18n/navigation";
import { Suspense, useEffect, useLayoutEffect, useRef, useState } from "react";
import { useTranslations } from "next-intl";
import { Compass, Menu, X } from "lucide-react";
import { Button, buttonVariants } from "@/components/ui/button";
import { SearchBar } from "@/components/home/search-bar";
import { AccountControls } from "@/components/site/account-controls";
import { CurrencySwitcher } from "@/components/site/currency-switcher";
import { LanguageSwitcher } from "@/components/site/language-switcher";
import { SiteDock } from "@/components/site/site-dock";
import { ThemeToggle } from "@/components/site/theme-toggle";
import { useSearchDock } from "@/lib/search-dock-context";
import { useSession } from "@/lib/session";
import { scrollToTop } from "@/lib/lenis";
import { cn } from "@/lib/utils";

const NAV = [
  { href: "/", key: "home" },
  { href: "/destinations", key: "destinations" },
  { href: "/journal", key: "journal" },
  { href: "/about", key: "about" },
  { href: "/contact", key: "contact" },
] as const;

export function SiteHeader() {
  const t = useTranslations("nav");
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
  // docking happened slides the whole pill up off the top of the screen
  // and brings the bottom dock up in its place, a second, further stage of
  // the same scroll gesture rather than a separate trigger.
  const COLLAPSE_DISTANCE = 160;
  const [collapsed, setCollapsed] = useState(false);
  const dockScrollRef = useRef<number | null>(null);

  // Leaving the docked state resets cleanly: no scroll-position math needed
  // here, so it's adjusted directly during render (same pattern as
  // ToursGrid's page reset) instead of an effect + setState. Idempotent -
  // once collapsed is already false and the ref already cleared, this is a
  // no-op on every later render while !showSearch.
  if (!showSearch) {
    if (dockScrollRef.current !== null) dockScrollRef.current = null;
    if (collapsed) setCollapsed(false);
  }

  // Capturing where docking started, on the other hand, does need an
  // effect: window.scrollY is an impure read that can't happen during
  // render. It never calls setState, so it isn't a "set state in effect"
  // case at all.
  useEffect(() => {
    if (showSearch && dockScrollRef.current === null) {
      dockScrollRef.current = window.scrollY;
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

  // `collapsed` only ever gets set true through the home page's docking
  // sequence above (it needs dockScrollRef, which only starts capturing
  // once showSearch is true, which requires isHome) - on every other route
  // the dock never appeared at all, scrolled or not. Those pages don't have
  // a hero search bar to dock in the first place, so they don't get that
  // two-stage animation - just the same "past the pill threshold" scroll
  // point the header itself already shrinks at.
  const dockOpen = isHome ? collapsed : scrolled && !open;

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
    // The merged two-tier search row only ever renders md and up ("hidden
    // ... md:grid" below) - nav/acct themselves are also "hidden md:flex" on
    // mobile, so below md their measured width is 0 and this shrank the
    // whole header down to a tiny badge hugging just the logo instead of
    // leaving it full-width, uncovering most of the top strip to whatever
    // was scrolling underneath (no header, no blur - just a hole).
    const isDesktop = window.matchMedia("(min-width: 768px)").matches;
    if (!showSearch || !isDesktop || !row || !logo || !nav || !acct) {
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
      {/* The mobile nav panel below is only as tall as its own links, not a
          full-screen sheet - without a scrim behind it the hero (or
          whatever's scrolled to) stays fully visible and clickable right
          under it, which read as broken rather than an intentional dropdown.
          -z-10, not just an earlier position in the DOM: this is a
          position:fixed sibling of the (unpositioned, static) pill div
          below, and per CSS stacking rules a positioned element with
          z-index:auto always paints above static in-flow content regardless
          of source order - without the negative value the scrim covered
          the header bar and menu themselves, washing them out (bright white
          in dark mode, since it's bg-ink) and eating their clicks. */}
      {open && (
        <div
          className="fixed inset-0 -z-10 bg-ink/40 md:hidden"
          onClick={() => setOpen(false)}
          aria-hidden="true"
        />
      )}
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
          "transition-all duration-300 ease-out",
          // Asked for explicitly: the mobile dropdown (nested inside this
          // same div, below) should read as a frosted-glass panel with the
          // page showing through, not an opaque sheet - bg-canvas/95 is
          // nearly solid, which painted over whatever this div's own
          // background covered (bar *and* dropdown) regardless of any
          // transparency given to children stacked on top of it.
          open ? "bg-canvas/70 backdrop-blur-lg" : "bg-canvas/95",
          pillWidth === undefined && "w-full",
          // The floating, inset pill treatment is a desktop-only affordance -
          // on mobile it left a gap between the true top of the viewport and
          // the pill's own mt-3 margin, with nothing there to blur behind the
          // status bar as the page scrolled underneath it. Below md, stay
          // flush and full-width instead so there's never a raw sliver.
          pill && "md:mt-3 md:w-[min(96%,76rem)] md:rounded-full md:shadow-float",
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
          <Link
            ref={logoRef}
            href="/"
            onClick={(e) => {
              // On the home route next/link no-ops the identical URL; scroll
              // back to the top instead so the click still does something.
              if (isHome) {
                e.preventDefault();
                scrollToTop();
              }
            }}
            className="flex items-center gap-2.5"
          >
            <span className="flex size-9 items-center justify-center rounded-xl bg-rausch text-canvas">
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
                        {t(item.key)}
                      </span>
                      <span className="text-rausch">{t(item.key)}</span>
                    </span>
                  </span>
                </Link>
              );
            })}
          </nav>

          <div ref={acctRef} className="hidden items-center gap-1 md:flex">
            <Suspense fallback={null}>
              <LanguageSwitcher />
            </Suspense>
            <CurrencySwitcher />
            <ThemeToggle />
            <AccountControls client={client} signOut={signOut} className="items-center" />
          </div>

          <div className="flex items-center gap-1 md:hidden">
            <Suspense fallback={null}>
              <LanguageSwitcher />
            </Suspense>
            <ThemeToggle />
            <button
              type="button"
              className="relative inline-flex size-10 items-center justify-center rounded-full text-ink"
              aria-label={t("toggleMenu")}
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
            <div className="flex items-center justify-center px-4 pt-1 pb-3">
              <SearchBar compact />
            </div>
          </div>
        </div>

        {open && (
          // Transparency/blur lives on the shared parent above (it also
          // covers the header row), not here - this div only needs the
          // divider and spacing.
          <div className="border-t border-hairline px-5 py-4 md:hidden">
            <nav className="flex flex-col gap-1">
              {NAV.map((item) => (
                <Link
                  key={item.href}
                  href={item.href}
                  onClick={() => setOpen(false)}
                  className="rounded-md px-2 py-2 text-sm font-medium text-ink-body hover:bg-surface-soft"
                >
                  {t(item.key)}
                </Link>
              ))}
            </nav>
            <div className="mt-3 flex gap-3">
              {client ? (
                <Button variant="outline" className="flex-1" onClick={signOut}>
                  {t("signOut")}
                </Button>
              ) : (
                <>
                  <Link
                    href="/login"
                    onClick={() => setOpen(false)}
                    className={cn(buttonVariants({ variant: "outline" }), "flex-1")}
                  >
                    {t("logIn")}
                  </Link>
                  <Link
                    href="/register"
                    onClick={() => setOpen(false)}
                    className={cn(buttonVariants(), "flex-1")}
                  >
                    {t("register")}
                  </Link>
                </>
              )}
            </div>
          </div>
        )}
      </div>

      {/* Once the pill has slid up off the top, the dock rises from the
          bottom edge to carry navigation for the rest of the page. */}
      <SiteDock open={dockOpen} pathname={pathname} client={client} />
    </header>
  );
}
