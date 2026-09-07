"use client";

import { useTranslations } from "next-intl";
import { Minus, Plus } from "lucide-react";
import type { Guests } from "@/lib/search-dock-context";

const GUEST_ROWS: { key: keyof Guests; subKey: string }[] = [
  { key: "adults", subKey: "adultsSub" },
  { key: "children", subKey: "childrenSub" },
  { key: "infants", subKey: "infantsSub" },
  { key: "pets", subKey: "petsSub" },
];

/** Headcount summary, e.g. "2 guests, 1 infant". Infants/pets don't count
 * toward the traveler headcount itself (matches guestsCount/infantsCount/
 * petsCount usage in the search bar and the booking rail). */
export function guestsSummary(
  g: Guests,
  t: ReturnType<typeof useTranslations>,
) {
  const people = g.adults + g.children;
  if (people === 0 && g.infants === 0 && g.pets === 0) return t("addGuests");
  const parts: string[] = [];
  if (people) parts.push(t("guestsCount", { count: people }));
  if (g.infants) parts.push(t("infantsCount", { count: g.infants }));
  if (g.pets) parts.push(t("petsCount", { count: g.pets }));
  return parts.join(", ");
}

/**
 * Adults/children/infants/pets stepper rows. Shared by the hero search
 * bar's "Who" panel and the booking rail's travelers picker.
 */
export function GuestsPicker({
  guests,
  onChange,
}: {
  guests: Guests;
  onChange: (g: Guests) => void;
}) {
  const t = useTranslations("search");
  const set = (key: keyof Guests, delta: number) => {
    const next = { ...guests, [key]: Math.max(0, guests[key] + delta) };
    // Can't have children/infants/pets without an adult.
    if (key === "adults" && next.adults === 0) {
      next.children = 0;
      next.infants = 0;
      next.pets = 0;
    }
    if (key !== "adults" && next[key] > 0 && next.adults === 0) next.adults = 1;
    onChange(next);
  };
  return (
    <div className="divide-y divide-hairline px-3">
      {GUEST_ROWS.map((row) => {
        const label = t(row.key);
        return (
          <div key={row.key} className="flex items-center justify-between py-3.5">
            <div>
              <div className="text-sm font-semibold text-ink">{label}</div>
              <div className="text-xs text-ink-muted">{t(row.subKey)}</div>
            </div>
            <div className="flex items-center gap-3">
              <button
                type="button"
                aria-label={t("decrease", { label })}
                disabled={guests[row.key] === 0}
                onClick={() => set(row.key, -1)}
                className="grid size-8 place-items-center rounded-full border border-border-strong text-ink-muted transition-colors hover:border-ink disabled:opacity-40"
              >
                <Minus className="size-3.5" />
              </button>
              <span className="min-w-5 text-center text-sm tabular-nums text-ink">
                {guests[row.key]}
              </span>
              <button
                type="button"
                aria-label={t("increase", { label })}
                onClick={() => set(row.key, 1)}
                className="grid size-8 place-items-center rounded-full border border-border-strong text-ink-muted transition-colors hover:border-ink"
              >
                <Plus className="size-3.5" />
              </button>
            </div>
          </div>
        );
      })}
    </div>
  );
}
