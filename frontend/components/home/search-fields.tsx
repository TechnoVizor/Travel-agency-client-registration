"use client";

import { useRouter } from "next/navigation";
import { Popover } from "@base-ui/react/popover";
import { Search, MapPin, CalendarDays, Users } from "lucide-react";
import { Stepper } from "@/components/ui/stepper";
import { DESTINATIONS } from "@/lib/seed-data";
import { useSearchDock } from "@/lib/search-dock-context";
import { cn } from "@/lib/utils";

const WHEN_OPTIONS = ["Any week", "This weekend", "Next month", "Flexible dates"];

function triggerClass(compact?: boolean) {
  return cn(
    "group flex items-center gap-2.5 truncate rounded-full text-left outline-none transition-colors hover:bg-surface-soft focus-visible:bg-surface-soft data-[popup-open]:bg-surface-soft",
    compact ? "px-3.5 py-2.5" : "flex-1 px-3 py-2.5 sm:px-6 sm:py-3",
  );
}

function iconClass(compact?: boolean) {
  return cn(
    "shrink-0 text-ink-muted transition-colors group-hover:text-rausch group-data-[popup-open]:text-rausch",
    compact ? "block size-4" : "hidden size-4 sm:block",
  );
}

// Same vertical roll as the nav links: a duplicate rausch-colored copy of the
// label slides up into view on hover (or while the field's dropdown is open).
function RollLabel({ text, compact }: { text: string; compact?: boolean }) {
  return (
    <span className={cn("block truncate font-medium", compact ? "h-3.5 text-[10px]" : "h-4 text-xs")}>
      <span
        className={cn(
          "flex flex-col transition-transform duration-300 ease-out group-hover:-translate-y-1/2 group-data-[popup-open]:-translate-y-1/2",
          compact ? "leading-3.5" : "leading-4",
        )}
      >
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

export function WhereField({ compact }: { compact?: boolean }) {
  const { where, setWhere } = useSearchDock();
  return (
    <Popover.Root>
      <Popover.Trigger className={triggerClass(compact)}>
        <MapPin className={iconClass(compact)} strokeWidth={1.75} />
        <span className="min-w-0">
          <RollLabel text="Where" compact={compact} />
          {!compact && (
            <span className="block truncate text-sm text-ink-muted">{where ?? "Anywhere"}</span>
          )}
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
  );
}

export function WhenField({ compact }: { compact?: boolean }) {
  const { when, setWhen } = useSearchDock();
  return (
    <Popover.Root>
      <Popover.Trigger className={triggerClass(compact)}>
        <CalendarDays className={iconClass(compact)} strokeWidth={1.75} />
        <span className="min-w-0">
          <RollLabel text="When" compact={compact} />
          {!compact && (
            <span className="block truncate text-sm text-ink-muted">{when ?? "Any week"}</span>
          )}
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
  );
}

export function WhoField({ compact }: { compact?: boolean }) {
  const { travelers, setTravelers } = useSearchDock();
  return (
    <Popover.Root>
      <Popover.Trigger className={triggerClass(compact)}>
        <Users className={iconClass(compact)} strokeWidth={1.75} />
        <span className="min-w-0">
          <RollLabel text="Who" compact={compact} />
          {!compact && (
            <span className="block truncate text-sm text-ink-muted">
              {travelers} {travelers === 1 ? "traveler" : "travelers"}
            </span>
          )}
        </span>
      </Popover.Trigger>
      <FieldPopup>
        <Stepper label="Travelers" value={travelers} min={1} onChange={setTravelers} />
      </FieldPopup>
    </Popover.Root>
  );
}

export function SearchButton({ compact }: { compact?: boolean }) {
  const router = useRouter();
  return (
    <button
      type="button"
      onClick={() => router.push("/destinations")}
      aria-label="Search"
      className={cn(
        "inline-flex shrink-0 items-center justify-center rounded-full bg-rausch text-white transition-all hover:scale-105 hover:bg-rausch-active",
        compact ? "size-8" : "m-1.5 size-10 sm:m-2 sm:size-12",
      )}
    >
      <Search className={compact ? "size-3.5" : "size-4 sm:size-5"} />
    </button>
  );
}
