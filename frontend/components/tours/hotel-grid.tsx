"use client";

import { Children, useState } from "react";
import { useTranslations } from "next-intl";
import { Button } from "@/components/ui/button";

/** Cards shown before "show all" on phones; sm and up always show every card. */
const PREVIEW = 6;

/**
 * The hotel cards stay server-rendered; this only hides the tail on phones
 * (`hidden sm:block`, so next/image never fetches those photos until shown)
 * behind one button. Once expanded there is no collapse, twelve cards is
 * not worth a second state to undo.
 */
export function HotelGrid({ children }: { children: React.ReactNode }) {
  const t = useTranslations("tour");
  const [all, setAll] = useState(false);
  const cards = Children.toArray(children);
  const collapsed = !all && cards.length > PREVIEW;
  return (
    <>
      <div className="mt-6 grid grid-cols-1 gap-x-6 gap-y-8 sm:grid-cols-2 lg:grid-cols-3">
        {cards.map((card, i) => (
          <div key={i} className={collapsed && i >= PREVIEW ? "hidden sm:block" : undefined}>
            {card}
          </div>
        ))}
      </div>
      {collapsed && (
        <Button
          variant="outline"
          size="pill"
          className="mt-6 w-full sm:hidden"
          onClick={() => setAll(true)}
        >
          {t("showAllHotels", { count: cards.length })}
        </Button>
      )}
    </>
  );
}
