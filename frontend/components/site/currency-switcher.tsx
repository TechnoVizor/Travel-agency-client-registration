"use client";

import { useSyncExternalStore } from "react";
import { useRouter } from "next/navigation";
import { Select } from "@base-ui/react/select";
import { Check, ChevronDown } from "lucide-react";
import { cn } from "@/lib/utils";

// Kept short on purpose - the API knows ~30, but a header menu only needs the
// ones travellers actually pick. Add more here if asked.
const CURRENCIES = ["USD", "EUR", "GBP", "CAD", "AUD", "JPY"] as const;
const OPTIONS = CURRENCIES.map((c) => ({ value: c, label: c }));

const DEFAULT_CURRENCY = "USD";
// Nothing else on the page needs to react to a currency change instantly -
// the server catalogue (#13) re-reads the cookie on the next request, which
// `router.refresh()` triggers - so a plain module-level listener set is
// enough to keep this store's own snapshot in sync, no external event to
// subscribe to.
const currencyListeners = new Set<() => void>();

function readCurrencyCookie(): string {
  if (typeof document === "undefined") return DEFAULT_CURRENCY;
  const m = document.cookie.match(/(?:^|;\s*)currency=([^;]+)/);
  return m ? decodeURIComponent(m[1]) : DEFAULT_CURRENCY;
}

function subscribeCurrency(onChange: () => void) {
  currencyListeners.add(onChange);
  return () => currencyListeners.delete(onChange);
}

function getServerCurrencySnapshot() {
  return DEFAULT_CURRENCY;
}

function writeCurrencyCookie(value: string) {
  document.cookie = `currency=${value}; path=/; max-age=31536000; samesite=lax`;
  currencyListeners.forEach((notify) => notify());
}

/** Task #31. Stores the choice in a cookie the server catalogue reads (#13)
 *  and refreshes the route so prices re-render in the new currency. Custom
 *  Base UI menu, styled like DestinationsSort. */
export function CurrencySwitcher({ className }: { className?: string }) {
  const router = useRouter();
  // Reads the cookie via useSyncExternalStore instead of hydrating it into
  // state from an effect - SSR/first-paint use DEFAULT_CURRENCY either way,
  // then this corrects to the real cookie value with no setState-in-effect.
  const code = useSyncExternalStore(subscribeCurrency, readCurrencyCookie, getServerCurrencySnapshot);

  function onValueChange(next: string | null) {
    writeCurrencyCookie(next ?? DEFAULT_CURRENCY);
    router.refresh();
  }

  return (
    <Select.Root items={OPTIONS} value={code} onValueChange={onValueChange}>
      <Select.Trigger
        aria-label="Currency"
        className={cn(
          "group flex shrink-0 items-center gap-1 rounded-md px-1.5 py-2 text-sm font-medium text-ink-muted outline-none transition-colors hover:text-ink data-[popup-open]:text-ink focus-visible:ring-2 focus-visible:ring-ink",
          className,
        )}
      >
        <Select.Value className="whitespace-nowrap" />
        <Select.Icon className="shrink-0">
          <ChevronDown className="size-3.5 transition-transform duration-200 ease-out group-data-[popup-open]:rotate-180 motion-reduce:transition-none" />
        </Select.Icon>
      </Select.Trigger>
      <Select.Portal>
        <Select.Positioner
          side="bottom"
          align="end"
          sideOffset={8}
          alignItemWithTrigger={false}
          className="z-40 outline-none"
        >
          <Select.Popup
            className={cn(
              "min-w-[7rem] overflow-hidden rounded-2xl border border-hairline bg-popover p-1.5 shadow-float outline-none",
              "origin-[var(--transform-origin)] transition-[transform,opacity] duration-200 ease-[cubic-bezier(0.16,1,0.3,1)] motion-reduce:transition-none",
              "data-[starting-style]:-translate-y-1.5 data-[starting-style]:scale-95 data-[starting-style]:opacity-0",
              "data-[ending-style]:-translate-y-1 data-[ending-style]:scale-95 data-[ending-style]:opacity-0",
            )}
          >
            {OPTIONS.map((o) => (
              <Select.Item
                key={o.value}
                value={o.value}
                className={cn(
                  "flex cursor-pointer items-center justify-between gap-3 rounded-xl px-3 py-2 text-sm text-ink outline-none",
                  "data-[highlighted]:bg-surface-soft",
                )}
              >
                <Select.ItemText>{o.label}</Select.ItemText>
                <Select.ItemIndicator className="text-rausch">
                  <Check className="size-3.5" />
                </Select.ItemIndicator>
              </Select.Item>
            ))}
          </Select.Popup>
        </Select.Positioner>
      </Select.Portal>
    </Select.Root>
  );
}
