"use client";

import { useEffect, useRef } from "react";
import { WhereField, WhenField, WhoField, SearchButton } from "@/components/home/search-fields";
import { useSearchDock } from "@/lib/search-dock-context";
import { cn } from "@/lib/utils";

export function HeroSearch() {
  const { docked, setDocked } = useSearchDock();

  // Docks the exact instant this bar's top edge reaches the header's own
  // bottom edge (i.e. they'd start to overlap), rather than on some
  // approximate scroll offset, so it tracks the header's actual height
  // (which itself changes once the header becomes a pill).
  const sentinelRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    const check = () => {
      const bar = sentinelRef.current;
      const header = document.querySelector("header");
      if (!bar || !header) return;
      const barTop = bar.getBoundingClientRect().top;
      const headerBottom = header.getBoundingClientRect().bottom;
      setDocked(barTop <= headerBottom);
    };
    check();
    window.addEventListener("scroll", check, { passive: true });
    window.addEventListener("resize", check);
    return () => {
      window.removeEventListener("scroll", check);
      window.removeEventListener("resize", check);
    };
  }, [setDocked]);

  return (
    <div ref={sentinelRef}>
      <div
        className={cn(
          "flex w-full max-w-[640px] items-center divide-x divide-hairline-soft rounded-full border border-hairline bg-white shadow-float transition-all duration-500 ease-out hover:shadow-lg sm:max-w-[820px] lg:max-w-[1040px]",
          // Blurs and folds upward into the header rather than just fading,
          // so it reads as the same liquid the header's second row is made
          // of, not two unrelated bars swapping visibility.
          docked && "pointer-events-none -translate-y-3 scale-95 opacity-0 blur-md",
        )}
      >
        <WhereField />
        <WhenField />
        <WhoField />
        <SearchButton />
      </div>
    </div>
  );
}
