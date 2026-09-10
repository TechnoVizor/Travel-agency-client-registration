"use client";

import { useMemo, useState } from "react";
import { useTranslations } from "next-intl";
import { ChevronLeft, ChevronRight } from "lucide-react";
import type { DateRange } from "@/lib/search-dock-context";
import { cn } from "@/lib/utils";

const iso = (d: Date) =>
  `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(
    d.getDate(),
  ).padStart(2, "0")}`;
const parse = (s: string) => new Date(s + "T00:00:00");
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

/**
 * Two-month (one on mobile) range picker for the search bar's "When" tab.
 * No date library: a month is a flat array of Date | null cells, the range
 * is two ISO strings, and a hovered date previews the second endpoint.
 */
export function SearchCalendar({
  range,
  onChange,
}: {
  range: DateRange;
  onChange: (r: DateRange) => void;
}) {
  const t = useTranslations("search");
  const weekdays = t.raw("weekdays") as string[];
  const today = useMemo(() => {
    const d = new Date();
    d.setHours(0, 0, 0, 0);
    return d;
  }, []);
  const [view, setView] = useState(() => monthStart(today));
  const [hover, setHover] = useState<string | null>(null);

  const from = range.from ? parse(range.from) : null;
  const to = range.to ? parse(range.to) : null;
  const previewTo = !to && from && hover ? parse(hover) : to;
  const canBack = view.getTime() > monthStart(today).getTime();

  function pick(d: Date) {
    const s = iso(d);
    if (!from || (from && to)) return onChange({ from: s, to: null });
    if (d.getTime() < from.getTime()) return onChange({ from: s, to: null });
    onChange({ from: range.from, to: s });
  }

  return (
    <div className="p-2">
      <div className="mb-1 flex items-center justify-between px-1">
        <button
          type="button"
          aria-label={t("prevMonth")}
          disabled={!canBack}
          onClick={() => setView((v) => addMonths(v, -1))}
          className="grid size-8 place-items-center rounded-full text-ink-muted transition-colors hover:bg-surface-soft disabled:opacity-30"
        >
          <ChevronLeft className="size-4" />
        </button>
        <button
          type="button"
          aria-label={t("nextMonth")}
          onClick={() => setView((v) => addMonths(v, 1))}
          className="grid size-8 place-items-center rounded-full text-ink-muted transition-colors hover:bg-surface-soft"
        >
          <ChevronRight className="size-4" />
        </button>
      </div>

      <div className="flex gap-6" onMouseLeave={() => setHover(null)}>
        <Month
          view={view}
          today={today}
          weekdays={weekdays}
          from={from}
          to={to}
          previewTo={previewTo}
          onPick={pick}
          onHover={setHover}
        />
        <div className="hidden sm:block">
          <Month
            view={addMonths(view, 1)}
            today={today}
            weekdays={weekdays}
            from={from}
            to={to}
            previewTo={previewTo}
            onPick={pick}
            onHover={setHover}
          />
        </div>
      </div>
    </div>
  );
}

function Month({
  view,
  today,
  weekdays,
  from,
  to,
  previewTo,
  onPick,
  onHover,
}: {
  view: Date;
  today: Date;
  weekdays: string[];
  from: Date | null;
  to: Date | null;
  previewTo: Date | null;
  onPick: (d: Date) => void;
  onHover: (s: string | null) => void;
}) {
  const cells = daysOfMonth(view);
  const label = view.toLocaleDateString("en-US", {
    month: "long",
    year: "numeric",
  });
  return (
    <div className="w-64 shrink-0">
      <p className="mb-2 text-center text-sm font-semibold text-ink">{label}</p>
      <div className="mb-1 grid grid-cols-7 text-center text-[11px] font-medium text-ink-muted-soft">
        {weekdays.map((d) => (
          <span key={d}>{d}</span>
        ))}
      </div>
      <div className="grid grid-cols-7 gap-y-1">
        {cells.map((d, i) => {
          if (!d) return <span key={i} />;
          const t = d.getTime();
          const past = t < today.getTime();
          const isFrom = from && t === from.getTime();
          const isTo = previewTo && t === previewTo.getTime();
          const inRange =
            from && previewTo && t > from.getTime() && t < previewTo.getTime();
          const end = isFrom || isTo;
          return (
            <button
              key={i}
              type="button"
              disabled={past}
              onMouseEnter={() => onHover(iso(d))}
              onClick={() => onPick(d)}
              className={cn(
                "relative mx-auto grid size-9 place-items-center text-sm transition-colors",
                past && "cursor-not-allowed text-ink-muted-soft line-through",
                !past && !end && !inRange && "rounded-full hover:bg-surface-soft",
                inRange && "bg-surface-soft",
                (isFrom || (inRange && d.getDay() === 1)) && "rounded-l-full",
                (isTo || (inRange && d.getDay() === 0)) && "rounded-r-full",
                end && "rounded-full bg-ink font-semibold text-canvas",
              )}
            >
              {d.getDate()}
            </button>
          );
        })}
      </div>
    </div>
  );
}
