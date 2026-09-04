"use client";

import { useEffect, useRef, useState } from "react";
import { useRouter } from "next/navigation";
import { Popover } from "@base-ui/react/popover";
import { Search, MapPin, CalendarDays, Users } from "lucide-react";
import { Stepper } from "@/components/ui/stepper";
import { DESTINATIONS } from "@/lib/seed-data";
import { cn } from "@/lib/utils";

const WHEN_OPTIONS = ["Any week", "This weekend", "Next month", "Flexible dates"];

const triggerClass =
  "group flex flex-1 items-center gap-2.5 truncate rounded-full px-3 py-2.5 text-left outline-none transition-colors hover:bg-surface-soft focus-visible:bg-surface-soft data-[popup-open]:bg-surface-soft sm:px-6 sm:py-3";

const iconClass =
  "hidden size-4 shrink-0 text-ink-muted transition-colors group-hover:text-rausch group-data-[popup-open]:text-rausch sm:block";

// Same vertical roll as the nav links: a duplicate rausch-colored copy of the
// label slides up into view on hover (or while the field's dropdown is open).
function RollLabel({ text }: { text: string }) {
  return (
    <span className="block h-4 truncate text-xs font-medium">
      <span className="flex flex-col leading-4 transition-transform duration-300 ease-out group-hover:-translate-y-1/2 group-data-[popup-open]:-translate-y-1/2">
        <span className="text-ink">{text}</span>
        <span className="text-rausch">{text}</span>
      </span>
    </span>
  );
}

function FieldPopup({ children }: { children: React.ReactNode }) {
  return (
    <Popover.Portal>
      <Popover.Positioner sideOffset={12} align="start" className="z-40">
        <Popover.Popup className="w-72 origin-top rounded-2xl border border-hairline bg-white p-3 shadow-float outline-none transition-[transform,opacity] data-[ending-style]:scale-95 data-[ending-style]:opacity-0 data-[starting-style]:scale-95 data-[starting-style]:opacity-0">
          {children}
        </Popover.Popup>
      </Popover.Positioner>
    </Popover.Portal>
  );
}

const optionClass =
  "flex w-full items-center justify-between rounded-lg px-3 py-2 text-left text-sm text-ink transition-colors hover:bg-surface-soft";

export function HeroSearch() {
  const router = useRouter();
  const [where, setWhere] = useState<string | null>(null);
  const [when, setWhen] = useState<string | null>(null);
  const [travelers, setTravelers] = useState(2);

  // A sentinel left behind at the bar's normal spot in the document flow.
  // Once it scrolls above the viewport, the bar itself switches to a fixed,
  // rotated dock on the right edge; scrolling back up undocks it. Watching
  // a separate sentinel (rather than the bar itself) avoids the bar's own
  // position:fixed state feeding back into the observer.
  const sentinelRef = useRef<HTMLDivElement>(null);
  const [docked, setDocked] = useState(false);

  useEffect(() => {
    const el = sentinelRef.current;
    if (!el) return;
    const observer = new IntersectionObserver(
      ([entry]) => setDocked(!entry.isIntersecting && entry.boundingClientRect.top < 0),
      { threshold: 0 },
    );
    observer.observe(el);
    return () => observer.disconnect();
  }, []);

  return (
    <>
      <div ref={sentinelRef} aria-hidden className="h-px w-full" />
      <div
        className={cn(
          "flex items-center divide-x divide-hairline-soft rounded-full border border-hairline bg-white shadow-float transition-all duration-500 ease-out hover:shadow-lg",
          docked
            ? "fixed right-4 top-1/2 z-40 w-[380px] -translate-y-1/2 rotate-90"
            : "relative w-full max-w-[640px] sm:max-w-[820px] lg:max-w-[1040px]",
        )}
      >
      <Popover.Root>
        <Popover.Trigger className={triggerClass}>
          <MapPin className={iconClass} strokeWidth={1.75} />
          <span className="min-w-0">
            <RollLabel text="Where" />
            <span className="block truncate text-sm text-ink-muted">
              {where ?? "Anywhere"}
            </span>
          </span>
        </Popover.Trigger>
        <FieldPopup>
          <div className="flex flex-col gap-0.5">
            {DESTINATIONS.map((d) => (
              <Popover.Close
                key={d.city}
                type="button"
                onClick={() => setWhere(d.city)}
                className={optionClass}
              >
                <span>{d.city}</span>
                <span className="text-xs text-ink-muted">{d.detail}</span>
              </Popover.Close>
            ))}
          </div>
        </FieldPopup>
      </Popover.Root>

      <Popover.Root>
        <Popover.Trigger className={triggerClass}>
          <CalendarDays className={iconClass} strokeWidth={1.75} />
          <span className="min-w-0">
            <RollLabel text="When" />
            <span className="block truncate text-sm text-ink-muted">
              {when ?? "Any week"}
            </span>
          </span>
        </Popover.Trigger>
        <FieldPopup>
          <div className="flex flex-col gap-0.5">
            {WHEN_OPTIONS.map((option) => (
              <Popover.Close
                key={option}
                type="button"
                onClick={() => setWhen(option)}
                className={optionClass}
              >
                {option}
              </Popover.Close>
            ))}
          </div>
        </FieldPopup>
      </Popover.Root>

      <Popover.Root>
        <Popover.Trigger className={triggerClass}>
          <Users className={iconClass} strokeWidth={1.75} />
          <span className="min-w-0">
            <RollLabel text="Who" />
            <span className="block truncate text-sm text-ink-muted">
              {travelers} {travelers === 1 ? "traveler" : "travelers"}
            </span>
          </span>
        </Popover.Trigger>
        <FieldPopup>
          <Stepper
            label="Travelers"
            value={travelers}
            min={1}
            onChange={setTravelers}
          />
        </FieldPopup>
      </Popover.Root>

      <button
        type="button"
        onClick={() => router.push("/destinations")}
        aria-label="Search"
        className="m-1.5 inline-flex size-10 shrink-0 items-center justify-center rounded-full bg-rausch text-white transition-all hover:scale-105 hover:bg-rausch-active sm:m-2 sm:size-12"
      >
        <Search className="size-4 sm:size-5" />
      </button>
      </div>
    </>
  );
}
