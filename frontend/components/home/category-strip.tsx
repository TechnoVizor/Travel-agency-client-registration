import { Link } from "@/lib/i18n/navigation";
import { getTranslations } from "next-intl/server";
import { PREFERENCE_OPTIONS } from "@/lib/types";

export async function CategoryStrip({
  active,
  hrefFor,
}: {
  active?: string;
  hrefFor: (category?: string) => string;
}) {
  const t = await getTranslations("destinations");
  // ponytail: labels come from the "categories" string array, zipped by index
  // onto PREFERENCE_OPTIONS ids - both lists share the same 6 entries/order
  // (registration preferences + destination categories), so this stays in
  // sync without a second translated id->label lookup. Re-key if they diverge.
  const labels = t.raw("categories") as string[];
  return (
    <div className="no-scrollbar flex gap-2 overflow-x-auto pb-1">
      {PREFERENCE_OPTIONS.map((option, i) => {
        const isActive = active === option.id;
        return (
          <Link
            key={option.id}
            href={hrefFor(isActive ? undefined : option.id)}
            aria-current={isActive ? "true" : undefined}
            className={
              isActive
                ? "whitespace-nowrap rounded-full border border-ink bg-ink px-3.5 py-1.5 text-xs font-medium text-canvas transition-colors"
                : "whitespace-nowrap rounded-full border border-hairline px-3.5 py-1.5 text-xs font-medium text-ink-muted transition-colors hover:border-ink hover:text-ink"
            }
          >
            {labels[i]}
          </Link>
        );
      })}
    </div>
  );
}
