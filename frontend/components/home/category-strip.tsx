import Link from "next/link";
import { getTranslations } from "next-intl/server";

export async function CategoryStrip() {
  const t = await getTranslations("destinations");
  const categories = t.raw("categories") as string[];
  return (
    <div className="no-scrollbar flex gap-2 overflow-x-auto pb-1">
      {categories.map((label) => (
        <Link
          key={label}
          href="/destinations"
          className="whitespace-nowrap rounded-full border border-hairline px-3.5 py-1.5 text-xs font-medium text-ink-muted transition-colors hover:border-ink hover:text-ink"
        >
          {label}
        </Link>
      ))}
    </div>
  );
}
