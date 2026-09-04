import { CATEGORIES } from "@/lib/seed-data";

export function CategoryStrip() {
  return (
    <div className="flex gap-3 overflow-x-auto pb-1">
      {CATEGORIES.map((label) => (
        <span
          key={label}
          className="whitespace-nowrap rounded-2xl border border-hairline bg-white px-4 py-2 text-sm text-ink-body"
        >
          {label}
        </span>
      ))}
    </div>
  );
}
