"use client";

import { createContext, useContext, useMemo, useState } from "react";

export type DateRange = { from: string | null; to: string | null };
export type Guests = {
  adults: number;
  children: number;
  infants: number;
  pets: number;
};

const EMPTY_GUESTS: Guests = { adults: 0, children: 0, infants: 0, pets: 0 };

type SearchDockValue = {
  docked: boolean;
  setDocked: (v: boolean) => void;

  where: string | null;
  setWhere: (v: string | null) => void;

  /** Exact check-in / check-out, ISO date strings (yyyy-mm-dd). */
  range: DateRange;
  setRange: (v: DateRange) => void;
  /** A loose choice ("weekend" | "week" | "month") when exact dates aren't set. */
  flexible: string | null;
  setFlexible: (v: string | null) => void;

  guests: Guests;
  setGuests: (v: Guests) => void;
  /** adults + children (infants and pets don't count toward the headline). */
  guestCount: number;
};

const SearchDockContext = createContext<SearchDockValue | null>(null);

/**
 * Shared state for the hero search bar. Lets the full-size bar (in the
 * hero) and the compact bar the header absorbs on scroll be two renderings
 * of the same selection rather than two bars that happen to look alike.
 */
export function SearchDockProvider({ children }: { children: React.ReactNode }) {
  const [docked, setDocked] = useState(false);
  const [where, setWhere] = useState<string | null>(null);
  const [range, setRange] = useState<DateRange>({ from: null, to: null });
  const [flexible, setFlexible] = useState<string | null>(null);
  const [guests, setGuests] = useState<Guests>(EMPTY_GUESTS);

  const value = useMemo<SearchDockValue>(
    () => ({
      docked,
      setDocked,
      where,
      setWhere,
      range,
      setRange,
      flexible,
      setFlexible,
      guests,
      setGuests,
      guestCount: guests.adults + guests.children,
    }),
    [docked, where, range, flexible, guests],
  );

  return (
    <SearchDockContext.Provider value={value}>
      {children}
    </SearchDockContext.Provider>
  );
}

export function useSearchDock() {
  const ctx = useContext(SearchDockContext);
  if (!ctx) throw new Error("useSearchDock must be used inside SearchDockProvider");
  return ctx;
}
