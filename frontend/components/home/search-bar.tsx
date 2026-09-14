"use client";

import { Fragment, useId, useRef, useState } from "react";
import { useRouter } from "@/lib/i18n/navigation";
import { useTranslations } from "next-intl";
import { AnimatePresence, motion } from "motion/react";
import { MapPin, CalendarDays, Users, Search } from "lucide-react";
import { SearchCalendar } from "@/components/home/search-calendar";
import { GuestsPicker, guestsSummary } from "@/components/home/guests-picker";
import { Tooltip } from "@/components/ui/tooltip";
import { scrollToTop } from "@/lib/lenis";
import type { DestinationCity } from "@/lib/types";
import { useSearchDock, type DateRange } from "@/lib/search-dock-context";
import { cn } from "@/lib/utils";

type Segment = "where" | "when" | "who";

const EASE = [0.2, 0, 0, 1] as const;

const FLEX_OPTIONS = [
  { id: "weekend", key: "flexWeekend" },
  { id: "week", key: "flexWeek" },
  { id: "month", key: "flexMonth" },
];

// Vertical label roll, same motion as the nav links.
function RollLabel({ text, compact }: { text: string; compact?: boolean }) {
  return (
    <span className={cn("block truncate font-medium", compact ? "h-3.5 text-[10px]" : "h-4 text-xs")}>
      <span className="flex flex-col leading-[inherit] transition-transform duration-300 ease-out group-hover:-translate-y-1/2 group-data-[active=true]:-translate-y-1/2">
        <span className="text-ink">{text}</span>
        <span className="text-rausch">{text}</span>
      </span>
    </span>
  );
}

export function SearchBar({ compact = false }: { compact?: boolean }) {
  const t = useTranslations("search");
  const router = useRouter();
  const {
    where,
    setWhere,
    range,
    setRange,
    flexible,
    setFlexible,
    guests,
    setGuests,
  } = useSearchDock();
  const [active, setActive] = useState<Segment | null>(null);
  const [openUp, setOpenUp] = useState(false);
  const bgId = useId();
  const barRef = useRef<HTMLDivElement>(null);

  const measure = () => {
    const r = barRef.current?.getBoundingClientRect();
    if (r) setOpenUp(window.innerHeight - r.bottom < 440);
  };
  const close = () => setActive(null);
  const open = (s: Segment) => {
    measure();
    setActive(s);
  };
  // In the docked pill there's no room to drop a panel (and its container
  // clips it), so a tap just sends you back up to the full hero bar.
  const toggle = (s: Segment) =>
    compact ? scrollToTop() : active === s ? setActive(null) : open(s);

  const hasGuests =
    guests.adults + guests.children + guests.infants + guests.pets > 0;
  const rangeLabel =
    range.from && range.to
      ? `${fmt(range.from)} – ${fmt(range.to)}`
      : flexible
        ? t(FLEX_OPTIONS.find((o) => o.id === flexible)?.key ?? "addDates")
        : t("addDates");

  function submit() {
    const params = new URLSearchParams();
    if (where) params.set("where", where);
    if (range.from) params.set("from", range.from);
    if (range.to) params.set("to", range.to);
    if (flexible && !range.from) params.set("flexible", flexible);
    const people = guests.adults + guests.children;
    if (people) params.set("guests", String(people));
    close();
    router.push(`/destinations${params.toString() ? `?${params}` : ""}`);
  }

  const iconCls = cn(
    "shrink-0 text-ink-muted transition-colors group-hover:text-rausch group-data-[active=true]:text-rausch",
    compact ? "size-4" : "hidden size-4 sm:block",
  );

  const searchButton = (
    <button
      type="button"
      onClick={submit}
      aria-label={t("search")}
      className={cn(
        "m-1 inline-flex shrink-0 items-center justify-center gap-2 overflow-hidden rounded-full bg-ink font-medium text-canvas transition-all hover:bg-rausch",
        compact ? "size-8" : "h-11 sm:h-12",
        compact ? "" : active ? "px-5" : "aspect-square px-0",
      )}
    >
      <Search className={compact ? "size-3.5" : "size-4 sm:size-[18px]"} />
      {!compact && active && <span className="text-sm">{t("search")}</span>}
    </button>
  );

  return (
    <div ref={barRef} className={cn("relative", compact ? "w-max" : "w-full max-w-[640px] sm:max-w-[820px] lg:max-w-[900px]")}>
      {active && (
        <button
          type="button"
          aria-label={t("close")}
          onClick={close}
          className="fixed inset-0 z-30 cursor-default"
        />
      )}

      <div
        className={cn(
          "relative z-40 flex items-center rounded-full border border-hairline bg-popover transition-shadow",
          active ? "shadow-lg" : "shadow-float hover:shadow-lg",
          compact ? "gap-0.5 p-1" : !active && "divide-x divide-hairline-soft",
        )}
      >
        {(["where", "when", "who"] as Segment[]).map((seg) => {
          const isActive = active === seg;
          const label = t(seg);
          const value =
            seg === "where"
              ? (where ?? t("anywhere"))
              : seg === "when"
                ? rangeLabel
                : guestsSummary(guests, t);
          const filled =
            (seg === "where" && !!where) ||
            (seg === "when" && !!(range.from || flexible)) ||
            (seg === "who" && hasGuests);
          const Icon = seg === "where" ? MapPin : seg === "when" ? CalendarDays : Users;
          const btn = (
            <button
              type="button"
              data-active={isActive}
              onClick={() => toggle(seg)}
              className={cn(
                "group relative flex items-center gap-2.5 truncate rounded-full text-left outline-none focus-visible:ring-2 focus-visible:ring-ink focus-visible:ring-offset-2",
                compact ? "px-3.5 py-2" : "flex-1 px-3 py-2.5 sm:px-6 sm:py-3.5",
              )}
            >
              {isActive && (
                <motion.span
                  layoutId={`${bgId}-seg-bg`}
                  transition={{ type: "spring", stiffness: 400, damping: 34 }}
                  className="absolute inset-0 -z-10 rounded-full bg-popover shadow-float ring-1 ring-hairline"
                />
              )}
              {!isActive && active && (
                <span className="absolute inset-0 -z-10 rounded-full bg-surface-soft/60" />
              )}
              <Icon className={iconCls} strokeWidth={1.75} />
              <span className="min-w-0">
                <RollLabel text={label} compact={compact} />
                {!compact && (
                  <span
                    className={cn(
                      "block truncate text-sm",
                      filled ? "text-ink" : "text-ink-muted",
                    )}
                  >
                    {value}
                  </span>
                )}
              </span>
            </button>
          );
          return compact ? (
            <Tooltip key={seg} label={`${label}: ${value}`} side="bottom">
              {btn}
            </Tooltip>
          ) : (
            <Fragment key={seg}>{btn}</Fragment>
          );
        })}

        {compact ? (
          <Tooltip label={t("search")} side="bottom">
            {searchButton}
          </Tooltip>
        ) : (
          searchButton
        )}
      </div>

      <AnimatePresence>
        {active && (
          <motion.div
            key="panel"
            initial={{ opacity: 0, y: openUp ? -8 : 8, scale: 0.97 }}
            animate={{ opacity: 1, y: 0, scale: 1 }}
            exit={{ opacity: 0, y: openUp ? -8 : 8, scale: 0.97 }}
            transition={{ duration: 0.22, ease: EASE }}
            style={{ transformOrigin: openUp ? "bottom center" : "top center" }}
            className={cn(
              "absolute z-40 overflow-hidden rounded-3xl border border-hairline bg-popover p-2 shadow-float",
              openUp ? "bottom-[calc(100%+12px)]" : "top-[calc(100%+12px)]",
              active === "where" && "left-0 w-[min(90vw,380px)]",
              active === "when" && "left-1/2 w-[min(94vw,600px)] -translate-x-1/2",
              active === "who" && "right-0 w-[min(90vw,420px)]",
            )}
          >
            <AnimatePresence mode="wait">
              <motion.div
                key={active}
                initial={{ opacity: 0, y: 6 }}
                animate={{ opacity: 1, y: 0 }}
                exit={{ opacity: 0, y: -6 }}
                transition={{ duration: 0.16, ease: EASE }}
              >
                {active === "where" && (
                  <WherePanel
                    value={where}
                    onPick={(c) => {
                      setWhere(c);
                      open("when");
                    }}
                  />
                )}
                {active === "when" && (
                  <WhenPanel
                    range={range}
                    flexible={flexible}
                    onRange={(r) => {
                      setRange(r);
                      setFlexible(null);
                      if (r.from && r.to) open("who");
                    }}
                    onFlex={(id) => {
                      setFlexible(id);
                      setRange({ from: null, to: null });
                      open("who");
                    }}
                  />
                )}
                {active === "who" && (
                  <GuestsPicker guests={guests} onChange={setGuests} />
                )}
              </motion.div>
            </AnimatePresence>
          </motion.div>
        )}
      </AnimatePresence>
    </div>
  );
}

function WherePanel({
  value,
  onPick,
}: {
  value: string | null;
  onPick: (city: string) => void;
}) {
  const t = useTranslations("search");
  const td = useTranslations("destinations");
  const cities = td.raw("cities") as DestinationCity[];
  const [q, setQ] = useState("");
  const list = cities.filter((d) =>
    d.city.toLowerCase().includes(q.trim().toLowerCase()),
  );
  return (
    <div className="p-2">
      <div className="mb-2 flex items-center gap-2 rounded-xl border border-hairline px-3 py-2.5 focus-within:border-ink">
        <Search className="size-4 shrink-0 text-ink-muted" />
        <input
          autoFocus
          value={q}
          onChange={(e) => setQ(e.target.value)}
          placeholder={t("searchDestinations")}
          className="w-full bg-transparent text-sm text-ink outline-none placeholder:text-ink-muted-soft"
        />
      </div>
      <p className="px-2 pb-1 pt-2 font-mono text-[11px] uppercase tracking-wider text-ink-muted">
        {t("suggestedDestinations")}
      </p>
      <ul className="max-h-72 overflow-y-auto">
        {list.map((d) => (
          <li key={d.city}>
            <button
              type="button"
              onClick={() => onPick(d.city)}
              className={cn(
                "flex w-full items-center gap-3 rounded-xl px-2 py-2.5 text-left transition-colors hover:bg-surface-soft",
                value === d.city && "bg-surface-soft",
              )}
            >
              <span className="grid size-10 shrink-0 place-items-center rounded-lg border border-hairline text-lg">
                {d.icon}
              </span>
              <span className="min-w-0">
                <span className="block truncate text-sm font-medium text-ink">{d.city}</span>
                <span className="block truncate text-xs text-ink-muted">{d.detail}</span>
              </span>
            </button>
          </li>
        ))}
        {list.length === 0 && (
          <li className="px-2 py-6 text-center text-sm text-ink-muted">
            {t("noMatches")}
          </li>
        )}
      </ul>
    </div>
  );
}

function WhenPanel({
  range,
  flexible,
  onRange,
  onFlex,
}: {
  range: DateRange;
  flexible: string | null;
  onRange: (r: DateRange) => void;
  onFlex: (id: string) => void;
}) {
  const t = useTranslations("search");
  const [tab, setTab] = useState<"dates" | "flexible">(
    flexible && !range.from ? "flexible" : "dates",
  );
  return (
    <div className="p-1">
      <div className="mx-auto mb-1 flex w-max rounded-full bg-surface-soft p-1">
        {(["dates", "flexible"] as const).map((key) => (
          <button
            key={key}
            type="button"
            onClick={() => setTab(key)}
            className={cn(
              "rounded-full px-4 py-1.5 text-sm font-medium transition-colors",
              tab === key ? "bg-canvas text-ink shadow-float" : "text-ink-muted",
            )}
          >
            {key === "dates" ? t("tabDates") : t("tabFlexible")}
          </button>
        ))}
      </div>

      {tab === "dates" ? (
        <SearchCalendar range={range} onChange={onRange} />
      ) : (
        <div className="flex flex-wrap justify-center gap-2 p-4">
          {FLEX_OPTIONS.map((o) => (
            <button
              key={o.id}
              type="button"
              onClick={() => onFlex(o.id)}
              className={cn(
                "rounded-full border px-4 py-2 text-sm transition-colors",
                flexible === o.id
                  ? "border-ink bg-ink text-canvas"
                  : "border-hairline text-ink-body hover:border-ink",
              )}
            >
              {t(o.key)}
            </button>
          ))}
        </div>
      )}
    </div>
  );
}

function fmt(iso: string) {
  const d = new Date(iso + "T00:00:00");
  return d.toLocaleDateString("en-US", { month: "short", day: "numeric" });
}
