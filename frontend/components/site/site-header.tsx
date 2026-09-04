"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { useEffect, useState } from "react";
import { Compass, Menu, X } from "lucide-react";
import { Button, buttonVariants } from "@/components/ui/button";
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

  return (
    <header className="fixed inset-x-0 top-0 z-30 flex justify-center">
      <div
        className={cn(
          "w-full border-b border-hairline bg-canvas/95 backdrop-blur-sm transition-all duration-300 ease-out",
          pill &&
            "mt-3 w-[min(94%,64rem)] rounded-full border shadow-float",
        )}
      >
        <div
          className={cn(
            "flex min-h-16 items-center justify-between gap-8 px-5 transition-all duration-300 ease-out md:px-10 lg:px-20",
            pill && "px-4 md:px-6 lg:px-6",
          )}
        >
          <Link href="/" className="flex items-center gap-2.5">
            <span className="flex size-9 items-center justify-center rounded-xl bg-rausch text-white">
              <Compass className="size-5" strokeWidth={2} />
            </span>
            <span className="text-xl font-bold tracking-tight text-ink">Farhaven</span>
          </Link>

          <nav className="hidden items-center gap-1 md:flex">
            {NAV.map((item) => {
              const active =
                item.href === "/" ? pathname === "/" : pathname.startsWith(item.href);
              return (
                <Link
                  key={item.href}
                  href={item.href}
                  className={cn(
                    "group rounded-full px-3.5 py-2 text-sm transition-colors",
                    active ? "bg-rausch/10" : "hover:bg-surface-soft",
                  )}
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

          <div className="hidden items-center gap-3 md:flex">
            {client ? (
              <>
                <Link
                  href="/profile"
                  className="flex items-center gap-2 rounded-full py-1 pl-1 pr-3 text-sm text-ink-muted transition-colors hover:bg-surface-soft hover:text-ink"
                >
                  {client.avatarUrl ? (
                    // eslint-disable-next-line @next/next/no-img-element
                    <img
                      src={client.avatarUrl}
                      alt=""
                      className="size-7 rounded-full object-cover"
                    />
                  ) : (
                    <span className="flex size-7 items-center justify-center rounded-full bg-rausch text-xs font-semibold text-white">
                      {client.fullName.charAt(0).toUpperCase()}
                    </span>
                  )}
                  {client.fullName.split(" ")[0]}
                </Link>
                <Button variant="outline" size="pill" onClick={signOut}>
                  Sign out
                </Button>
              </>
            ) : (
              <>
                <Link href="/login" className={cn(buttonVariants({ variant: "outline", size: "pill" }))}>
                  Log in
                </Link>
                <Link
                  href="/register"
                  className={cn(buttonVariants({ size: "pill" }), "hover:bg-rausch-active")}
                >
                  Register
                </Link>
              </>
            )}
          </div>

          <button
            type="button"
            className="inline-flex size-10 items-center justify-center rounded-full text-ink md:hidden"
            aria-label="Toggle menu"
            onClick={() => setOpen((v) => !v)}
          >
            {open ? <X className="size-5" /> : <Menu className="size-5" />}
          </button>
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
    </header>
  );
}
