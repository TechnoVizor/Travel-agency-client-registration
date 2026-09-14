"use client";

import { useSearchParams } from "next/navigation";
import { useLocale, useTranslations } from "next-intl";
import { usePathname, useRouter } from "@/lib/i18n/navigation";
import { routing } from "@/lib/i18n/routing";
import { Select } from "@base-ui/react/select";
import { Check, ChevronDown } from "lucide-react";
import { cn } from "@/lib/utils";

const LABELS: Record<(typeof routing.locales)[number], string> = {
  en: "EN",
  ru: "RU",
  lv: "LV",
};

const OPTIONS = routing.locales.map((locale) => ({ value: locale, label: LABELS[locale] }));

/** Header language switcher (EN/RU/LV). Styled like CurrencySwitcher -
 *  same Base UI Select, same trigger shape - but locale-aware: it re-routes
 *  through next-intl's navigation so the current path (and any query
 *  string, e.g. destinations filters) survives the switch. */
export function LanguageSwitcher({ className }: { className?: string }) {
  const t = useTranslations("nav");
  const locale = useLocale();
  const pathname = usePathname();
  const searchParams = useSearchParams();
  const router = useRouter();

  function onValueChange(next: string | null) {
    if (!next || next === locale) return;
    const query = Object.fromEntries(searchParams.entries());
    router.replace({ pathname, query }, { locale: next });
  }

  return (
    <Select.Root items={OPTIONS} value={locale} onValueChange={onValueChange}>
      <Select.Trigger
        aria-label={t("language")}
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
