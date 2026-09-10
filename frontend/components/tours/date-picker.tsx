"use client";

import { useMemo, useState } from "react";
import { Popover } from "@base-ui/react/popover";
import { CalendarDays, ChevronLeft, ChevronRight } from "lucide-react";
import { cn } from "@/lib/utils";

const iso = (d: Date) =>
  `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(
    d.getDate(),
  ).padStart(2, "0")}`;
const parse = (s: string) => new Date(`${s}T00:00:00`);
const monthStart = (d: Date) => new Date(d.getFullYear(), d.getMonth(), 1);
const addMonths = (d: Date, n: number) =>
  new Date(d.getFullYear(), d.getMonth() + n, 1);

function daysOfMonth(view: Date) {
  const first = monthStart(view);
  const lead = (first.getDay() + 6) % 7; // Monday-first
  const count = new Date(view.getFullYear(), view.getMonth() + 1, 0).getDate();
  const cells: (Date | null)[] = Array.from({ length: lead }, () => null);
  for (let i = 1; i <= count; i++)
    cells.push(new Date(view.getFullYear(), view.getMonth(), i));
  return cells;
}

const WEEKDAYS = ["Mo", "Tu", "We", "Th", "Fr", "Sa", "Su"];

/**
 * Single-date picker for the booking rail's start date. A one-month,
 * single-value variant of the search bar's SearchCalendar (that one is a
 * two-month range picker with hover-preview logic, the wrong shape here).
 *
 * The popup is forced to always open below the trigger: `fallbackAxisSide:
 * "none"` in collisionAvoidance disables base-ui's default flip-to-top when
 * space runs out, sliding (shift) instead of flipping.
 */
export function DatePicker({
  value,
  onChange,
  label,
  className,
}: {
  value: string;
  onChange: (iso: string) => void;
  label: string;
  className?: string;
}) {
  const today = useMemo(() => {
    const d = new Date();
    d.setHours(0, 0, 0, 0);
    return d;
  }, []);
  const selected = parse(value);
  const [open, setOpen] = useState(false);
  const [view, setView] = useState(() => monthStart(selected));
  const canBack = view.getTime() > monthStart(today).getTime();
  const cells = daysOfMonth(view);
  const monthLabel = view.toLocaleDateString("en-US", {
    month: "long",
    year: "numeric",
  });

  function pick(d: Date) {
    onChange(iso(d));
    setOpen(false);
  }

  return (
    <Popover.Root open={open} onOpenChange={setOpen}>
      <Popover.Trigger
        aria-label={label}
        className={cn(
          "flex items-center gap-2 rounded-lg border border-hairline bg-transparent px-3 py-2 text-sm text-ink outline-none transition-colors hover:border-ink data-[popup-open]:border-ink",
          className,
        )}
      >
        <CalendarDays className="size-4 shrink-0 text-ink-muted" />
        {selected.toLocaleDateString("en-US", {
          month: "short",
          day: "numeric",
          year: "numeric",
        })}
      </Popover.Trigger>
      <Popover.Portal>
        <Popover.Positioner
          side="bottom"
          align="start"
          sideOffset={8}
          collisionAvoidance={{ side: "shift", align: "shift", fallbackAxisSide: "none" }}
          className="z-40 outline-none"
        >
          <Popover.Popup
            className={cn(
              "w-64 overflow-hidden rounded-2xl border border-hairline bg-popover p-3 shadow-float outline-none",
              "origin-[var(--transform-origin)] transition-[transform,opacity] duration-150 ease-out",
              "data-[starting-style]:scale-95 data-[starting-style]:opacity-0",
              "data-[ending-style]:scale-95 data-[ending-style]:opacity-0",
            )}
          >
            <div className="mb-1 flex items-center justify-between px-1">
              <button
                type="button"
                aria-label="Previous month"
                disabled={!canBack}
                onClick={() => setView((v) => addMonths(v, -1))}
                className="grid size-8 place-items-center rounded-full text-ink-muted transition-colors hover:bg-surface-soft disabled:opacity-30"
              >
                <ChevronLeft className="size-4" />
              </button>
              <p className="text-sm font-semibold text-ink">{monthLabel}</p>
              <button
                type="button"
                aria-label="Next month"
                onClick={() => setView((v) => addMonths(v, 1))}
                className="grid size-8 place-items-center rounded-full text-ink-muted transition-colors hover:bg-surface-soft"
              >
                <ChevronRight className="size-4" />
              </button>
            </div>
            <div className="mb-1 grid grid-cols-7 text-center text-[11px] font-medium text-ink-muted-soft">
              {WEEKDAYS.map((d) => (
                <span key={d}>{d}</span>
              ))}
            </div>
            <div className="grid grid-cols-7 gap-y-1">
              {cells.map((d, i) => {
                if (!d) return <span key={i} />;
                const t = d.getTime();
                const past = t < today.getTime();
                const isSelected = t === selected.getTime();
                return (
                  <button
                    key={i}
                    type="button"
                    disabled={past}
                    onClick={() => pick(d)}
                    className={cn(
                      "mx-auto grid size-9 place-items-center rounded-full text-sm transition-colors",
                      past && "cursor-not-allowed text-ink-muted-soft line-through",
                      !past && !isSelected && "hover:bg-surface-soft",
                      isSelected && "bg-ink font-semibold text-canvas",
                    )}
                  >
                    {d.getDate()}
                  </button>
                );
              })}
            </div>
          </Popover.Popup>
        </Popover.Positioner>
      </Popover.Portal>
    </Popover.Root>
  );
}
