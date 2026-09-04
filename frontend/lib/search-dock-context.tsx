"use client";

import { createContext, useContext, useState } from "react";

type SearchDockValue = {
  docked: boolean;
  setDocked: (v: boolean) => void;
  where: string | null;
  setWhere: (v: string | null) => void;
  when: string | null;
  setWhen: (v: string | null) => void;
  travelers: number;
  setTravelers: (v: number) => void;
};

const SearchDockContext = createContext<SearchDockValue | null>(null);

/**
 * Shared state for the hero search fields. Lets the full-size bar (in the
 * hero) and the compact fields the header absorbs on scroll be two
 * different renderings of the same underlying selection, rather than two
 * bars that happen to look similar.
 */
export function SearchDockProvider({ children }: { children: React.ReactNode }) {
  const [docked, setDocked] = useState(false);
  const [where, setWhere] = useState<string | null>(null);
  const [when, setWhen] = useState<string | null>(null);
  const [travelers, setTravelers] = useState(2);

  return (
    <SearchDockContext.Provider
      value={{ docked, setDocked, where, setWhere, when, setWhen, travelers, setTravelers }}
    >
      {children}
    </SearchDockContext.Provider>
  );
}

export function useSearchDock() {
  const ctx = useContext(SearchDockContext);
  if (!ctx) throw new Error("useSearchDock must be used inside SearchDockProvider");
  return ctx;
}
