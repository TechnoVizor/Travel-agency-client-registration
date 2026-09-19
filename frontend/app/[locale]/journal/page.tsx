import type { Metadata } from "next";
import { getTranslations } from "next-intl/server";
import { JournalCard, JournalFeatured } from "@/components/home/journal-card";
import { TextReveal } from "@/components/ui/text-reveal";
import { getJournal } from "@/lib/catalog";
import { pageMeta } from "@/lib/seo";
import { cn } from "@/lib/utils";

export async function generateMetadata(): Promise<Metadata> {
  const t = await getTranslations("seo");
  const m = t.raw("journal") as { title: string; description: string };
  return pageMeta({ ...m, path: "/journal" });
}

export default async function JournalPage() {
  const [t, posts] = await Promise.all([
    getTranslations("journal"),
    getJournal(),
  ]);
  // API returns newest first; the latest one gets the big slot.
  const [featured, ...rest] = posts;

  return (
    <div className="px-5 pt-14 pb-20 md:px-10 lg:px-20">
      <h1 className="tracking-display max-w-3xl text-5xl font-bold text-balance text-ink md:text-6xl">
        <TextReveal text={t("heading")} />
      </h1>
      <p className="mt-4 max-w-xl text-lg text-ink-muted">{t("kicker")}</p>

      <hr className="my-10 border-hairline" />

      {featured && <JournalFeatured post={featured} />}

      {rest.length > 0 && (
        // Exactly two leftovers stay two columns; a third empty one reads as a hole.
        <div
          className={cn(
            "mt-16 grid gap-x-6 gap-y-12 border-t border-hairline pt-12 sm:grid-cols-2",
            rest.length !== 2 && "lg:grid-cols-3",
          )}
        >
          {rest.map((post, i) => (
            <JournalCard
              key={post.id}
              post={post}
              index={i}
              wide={rest.length === 2}
            />
          ))}
        </div>
      )}
    </div>
  );
}
