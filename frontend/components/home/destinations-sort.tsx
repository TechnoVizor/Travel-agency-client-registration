"use client";

import { useRouter } from "@/i18n/navigation";
import { useTranslations } from "next-intl";
import { Select } from "@base-ui/react/select";
import { ArrowUpDown, Check, ChevronDown } from "lucide-react";
import { cn } from "@/lib/utils";

export function DestinationsSort({
  where,
  category,
  sort,
  className,
}: {
  where?: string;
  category?: string;
  sort?: string;
  className?: string;
}) {
  const t = useTranslations("destinations");
  const router = useRouter();

  const options = [
    { value: "", label: t("sortRecommended") },
    { value: "price_asc", label: t("sortPriceAsc") },
    { value: "price_desc", label: t("sortPriceDesc") },
    { value: "rating", label: t("sortRating") },
    { value: "popular", label: t("sortPopular") },
  ];

  function onValueChange(value: string | null) {
    const sp = new URLSearchParams();
    if (where) sp.set("where", where);
    if (category) sp.set("category", category);
    if (value) sp.set("sort", value);
    const qs = sp.toString();
    router.push(qs ? `/destinations?${qs}` : "/destinations");
  }

  return (
    <Select.Root items={options} value={sort ?? ""} onValueChange={onValueChange}>
      <Select.Trigger
        aria-label={t("sortBy")}
        className={cn(
          "flex shrink-0 items-center gap-2 rounded-full border border-hairline bg-white px-4 py-2.5 text-sm text-ink shadow-float outline-none transition-shadow hover:shadow-lg data-[popup-open]:shadow-lg",
          className,
        )}
      >
        <ArrowUpDown className="size-4 shrink-0 text-ink-muted" />
        <Select.Value className="whitespace-nowrap" />
        <Select.Icon className="shrink-0 text-ink-muted">
          <ChevronDown className="size-3.5" />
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
              "min-w-[11rem] overflow-hidden rounded-2xl border border-hairline bg-white p-1.5 shadow-float outline-none",
              "origin-[var(--transform-origin)] transition-[transform,opacity] duration-150 ease-out",
              "data-[starting-style]:scale-95 data-[starting-style]:opacity-0",
              "data-[ending-style]:scale-95 data-[ending-style]:opacity-0",
            )}
          >
            {options.map((o) => (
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
