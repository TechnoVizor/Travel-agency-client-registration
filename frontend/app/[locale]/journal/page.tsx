import type { Metadata } from "next";
import { getTranslations } from "next-intl/server";
import { JournalCard } from "@/components/home/journal-card";
import { TextReveal } from "@/components/ui/text-reveal";
import { getJournal } from "@/lib/catalog";
import { pageMeta } from "@/lib/seo";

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

  return (
    <div className="px-5 pt-14 pb-16 md:px-10 lg:px-20">
      <p className="mb-3 font-mono text-xs uppercase tracking-wider text-ink-muted">
        {t("kicker")}
      </p>
      <h1 className="tracking-display max-w-3xl text-4xl font-bold text-balance text-ink md:text-5xl">
        <TextReveal text={t("heading")} />
      </h1>

      <hr className="my-10 border-hairline" />

      <div className="grid gap-x-4 gap-y-12 sm:grid-cols-3">
        {posts.map((post, i) => (
          <JournalCard key={post.id} post={post} index={i} />
        ))}
      </div>
    </div>
  );
}
