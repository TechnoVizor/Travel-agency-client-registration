"use client";

import { useState } from "react";
import { Slider } from "@base-ui/react/slider";
import { useTranslations } from "next-intl";
import { Link, useRouter } from "@/lib/i18n/navigation";
import { formatPrice } from "@/lib/format";
import {
  PRICE_STEP,
  clampRange,
  destinationsHref,
  type TourFilterParams,
} from "@/lib/destinations-filters";
import { cn } from "@/lib/utils";

// #26 + #27: sidebar price-range + trip-length filters. Both are dual-thumb
// range sliders; dragging only updates the live label, releasing (or
// keyboard commit) pushes the narrowed values to the URL and the page
// re-filters server-side. A thumb parked on its bound drops that param, so
// the "Clear all" reset is just navigating to the params without them.

export function DestinationsFilters({
  params,
  priceBounds,
  dayBounds,
  currency,
  className,
}: {
  params: TourFilterParams;
  priceBounds: [number, number];
  dayBounds: [number, number];
  currency?: string;
  className?: string;
}) {
  const t = useTranslations("destinations");
  const router = useRouter();

  const [price, setPrice] = useState<number[]>(
    clampRange(params.priceMin, params.priceMax, priceBounds),
  );
  const [days, setDays] = useState<number[]>(
    clampRange(params.daysMin, params.daysMax, dayBounds),
  );

  const commit = (next: { price?: number[]; days?: number[] }) => {
    const [pMin, pMax] = next.price ?? price;
    const [dMin, dMax] = next.days ?? days;
    router.push(
      destinationsHref({
        ...params,
        priceMin: pMin > priceBounds[0] ? String(pMin) : undefined,
        priceMax: pMax < priceBounds[1] ? String(pMax) : undefined,
        daysMin: dMin > dayBounds[0] ? String(dMin) : undefined,
        daysMax: dMax < dayBounds[1] ? String(dMax) : undefined,
      }),
    );
  };

  const isFiltered =
    price[0] > priceBounds[0] ||
    price[1] < priceBounds[1] ||
    days[0] > dayBounds[0] ||
    days[1] < dayBounds[1];

  return (
    <aside
      className={cn(
        "grid grid-cols-1 content-start gap-6 sm:grid-cols-2 lg:sticky lg:top-24 lg:grid-cols-1 lg:self-start",
        className,
      )}
    >
      <h2 className="font-mono text-xs uppercase tracking-wider text-ink-muted sm:col-span-2 lg:col-span-1">
        {t("filters")}
      </h2>

      <Slider.Root
        value={price}
        min={priceBounds[0]}
        max={priceBounds[1]}
        step={PRICE_STEP}
        minStepsBetweenValues={1}
        onValueChange={(value) => setPrice(value as number[])}
        onValueCommitted={(value) => commit({ price: value as number[] })}
        className="flex flex-col gap-2"
      >
        <div className="flex items-baseline justify-between gap-3">
          <Slider.Label className="text-sm font-medium text-ink">
            {t("filterPrice")}
          </Slider.Label>
          <Slider.Value className="font-mono text-xs text-ink-muted tabular-nums">
            {(_, values) =>
              `${formatPrice(values[0] * 100, currency)} – ${formatPrice(values[1] * 100, currency)}`
            }
          </Slider.Value>
        </div>
        <Slider.Control className="flex w-full touch-none items-center py-2 select-none">
          <Slider.Track className="h-1 w-full rounded-full bg-hairline">
            <Slider.Indicator className="rounded-full bg-ink" />
            <Slider.Thumb className="size-4 rounded-full border border-ink bg-canvas shadow-float outline-none focus-within:outline-2 focus-within:outline-offset-2 focus-within:outline-ink" />
            <Slider.Thumb className="size-4 rounded-full border border-ink bg-canvas shadow-float outline-none focus-within:outline-2 focus-within:outline-offset-2 focus-within:outline-ink" />
          </Slider.Track>
        </Slider.Control>
      </Slider.Root>

      <Slider.Root
        value={days}
        min={dayBounds[0]}
        max={dayBounds[1]}
        step={1}
        minStepsBetweenValues={1}
        onValueChange={(value) => setDays(value as number[])}
        onValueCommitted={(value) => commit({ days: value as number[] })}
        className="flex flex-col gap-2"
      >
        <div className="flex items-baseline justify-between gap-3">
          <Slider.Label className="text-sm font-medium text-ink">
            {t("filterDuration")}
          </Slider.Label>
          <Slider.Value className="font-mono text-xs text-ink-muted tabular-nums">
            {(_, values) =>
              t("filterDurationValue", { min: values[0], max: values[1] })
            }
          </Slider.Value>
        </div>
        <Slider.Control className="flex w-full touch-none items-center py-2 select-none">
          <Slider.Track className="h-1 w-full rounded-full bg-hairline">
            <Slider.Indicator className="rounded-full bg-ink" />
            <Slider.Thumb className="size-4 rounded-full border border-ink bg-canvas shadow-float outline-none focus-within:outline-2 focus-within:outline-offset-2 focus-within:outline-ink" />
            <Slider.Thumb className="size-4 rounded-full border border-ink bg-canvas shadow-float outline-none focus-within:outline-2 focus-within:outline-offset-2 focus-within:outline-ink" />
          </Slider.Track>
        </Slider.Control>
      </Slider.Root>

      {isFiltered && (
        <Link
          href={destinationsHref({
            where: params.where,
            category: params.category,
            sort: params.sort,
          })}
          className="justify-self-start text-sm text-ink-muted underline underline-offset-4 transition-colors hover:text-ink sm:col-span-2 lg:col-span-1"
        >
          {t("clearFilters")}
        </Link>
      )}
    </aside>
  );
}
