"use client";

import { useState } from "react";
import { useRouter } from "@/lib/i18n/navigation";
import { useTranslations } from "next-intl";
import { Search } from "lucide-react";
import {
  destinationsHref,
  type TourFilterParams,
} from "@/lib/destinations-filters";
import { cn } from "@/lib/utils";

export function DestinationsSearch({
  params,
  className,
}: {
  params: TourFilterParams;
  className?: string;
}) {
  const t = useTranslations("search");
  const router = useRouter();
  const [q, setQ] = useState(params.where ?? "");

  function submit() {
    router.push(destinationsHref({ ...params, where: q.trim() || undefined }));
  }

  return (
    <div
      className={cn(
        "flex w-80 items-center gap-2.5 rounded-full border border-hairline bg-popover px-4 py-2.5 shadow-float transition-shadow focus-within:shadow-lg hover:shadow-lg",
        className,
      )}
    >
      <Search className="size-4 shrink-0 text-ink-muted" />
      <input
        value={q}
        onChange={(e) => setQ(e.target.value)}
        onKeyDown={(e) => e.key === "Enter" && submit()}
        placeholder={t("searchDestinations")}
        aria-label={t("searchDestinations")}
        className="w-full bg-transparent text-sm text-ink outline-none placeholder:text-ink-muted-soft"
      />
      <button
        type="button"
        onClick={submit}
        aria-label={t("search")}
        className="shrink-0 rounded-full bg-ink px-3.5 py-1.5 text-xs font-medium text-canvas transition-colors hover:bg-rausch"
      >
        {t("search")}
      </button>
    </div>
  );
}
