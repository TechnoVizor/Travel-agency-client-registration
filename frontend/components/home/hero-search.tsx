"use client";

import { useRouter } from "next/navigation";
import { Search } from "lucide-react";

const SEGMENTS = [
  { key: "where", label: "Where", placeholder: "Anywhere" },
  { key: "when", label: "When", placeholder: "Any week" },
  { key: "who", label: "Who", placeholder: "Add travelers" },
];

export function HeroSearch() {
  const router = useRouter();

  return (
    <div className="flex w-full max-w-[640px] items-center rounded-full border border-hairline bg-white shadow-float sm:max-w-[820px] lg:max-w-[1040px]">
      {SEGMENTS.map((seg, i) => (
        <button
          key={seg.key}
          type="button"
          onClick={() => router.push("/destinations")}
          className="flex-1 truncate rounded-full px-3 py-2.5 text-left transition-colors hover:bg-surface-soft sm:px-6 sm:py-3"
          style={i > 0 ? { borderLeft: "1px solid var(--hairline-soft)" } : undefined}
        >
          <span className="block truncate text-xs font-medium text-ink">
            {seg.label}
          </span>
          <span className="block truncate text-sm text-ink-muted">
            {seg.placeholder}
          </span>
        </button>
      ))}
      <button
        type="button"
        onClick={() => router.push("/destinations")}
        aria-label="Search"
        className="m-1.5 inline-flex size-10 shrink-0 items-center justify-center rounded-full bg-rausch text-white transition-colors hover:bg-rausch-active sm:m-2 sm:size-12"
      >
        <Search className="size-4 sm:size-5" />
      </button>
    </div>
  );
}
