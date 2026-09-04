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
    <div className="flex w-full max-w-[850px] items-center rounded-full border border-hairline bg-white shadow-float">
      {SEGMENTS.map((seg, i) => (
        <button
          key={seg.key}
          type="button"
          onClick={() => router.push("/destinations")}
          className="flex-1 rounded-full px-6 py-3 text-left transition-colors hover:bg-surface-soft"
          style={i > 0 ? { borderLeft: "1px solid var(--hairline-soft)" } : undefined}
        >
          <span className="block text-xs font-medium text-ink">{seg.label}</span>
          <span className="block text-sm text-ink-muted">{seg.placeholder}</span>
        </button>
      ))}
      <button
        type="button"
        onClick={() => router.push("/destinations")}
        aria-label="Search"
        className="m-2 inline-flex size-12 shrink-0 items-center justify-center rounded-full bg-rausch text-white transition-colors hover:bg-rausch-active"
      >
        <Search className="size-5" />
      </button>
    </div>
  );
}
