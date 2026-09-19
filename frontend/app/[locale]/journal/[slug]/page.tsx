import type { Metadata } from "next";
import { Link } from "@/lib/i18n/navigation";
import { notFound } from "next/navigation";
import { ArrowLeft } from "lucide-react";
import { getLocale, getTranslations } from "next-intl/server";
import { JournalCard } from "@/components/home/journal-card";
import { ArticleHero } from "@/components/ui/article-hero";
import { getJournal, getJournalPost } from "@/lib/catalog";
import { formatJournalDate } from "@/lib/format";
import { pageMeta, clampDescription, SITE_NAME, SITE_URL } from "@/lib/seo";
import { JsonLd } from "@/components/seo/json-ld";

export async function generateMetadata({
  params,
}: {
  params: Promise<{ slug: string }>;
}): Promise<Metadata> {
  const { slug } = await params;
  const post = await getJournalPost(slug);
  if (!post) return { title: "Post not found" };
  return pageMeta({
    title: post.title,
    description: clampDescription(post.excerpt),
    path: `/journal/${slug}`,
    images: [post.photoUrl],
    type: "article",
    publishedTime: post.publishedAt,
  });
}

export default async function JournalPostPage({
  params,
}: {
  params: Promise<{ slug: string }>;
}) {
  const { slug } = await params;
  const [t, post, locale, posts] = await Promise.all([
    getTranslations("journal"),
    getJournalPost(slug),
    getLocale(),
    getJournal(),
  ]);
  if (!post) notFound();

  const paragraphs = (post.body ?? post.excerpt).split("\n\n");
  // Without a body the excerpt is already the text, don't repeat it as a lead.
  const lead = post.body ? post.excerpt : null;
  const more = posts.filter((p) => p.slug !== slug).slice(0, 2);

  const articleLd = {
    "@context": "https://schema.org",
    "@type": "Article",
    headline: post.title,
    description: post.excerpt,
    image: [post.photoUrl],
    url: `${SITE_URL}/journal/${slug}`,
    ...(post.publishedAt ? { datePublished: post.publishedAt } : {}),
    author: { "@type": "Organization", name: SITE_NAME, url: SITE_URL },
    publisher: { "@type": "Organization", name: SITE_NAME, url: SITE_URL },
  };

  return (
    <>
      <JsonLd data={articleLd} />
      <div
        aria-hidden
        className="scroll-progress fixed inset-x-0 top-0 z-40 h-0.5 bg-ink"
      />
      <div className="mx-auto max-w-[720px] px-5 pt-8 pb-5 md:px-10">
        <Link
          href="/journal"
          className="inline-flex items-center gap-1.5 text-sm text-ink"
        >
          <ArrowLeft className="size-4" />
          {t("backToJournal")}
        </Link>
      </div>

      <ArticleHero
        photo={post.photoUrl}
        title={post.title}
        kicker={formatJournalDate(post.publishedAt, locale)}
      />

      <article className="mx-auto max-w-[720px] px-5 py-14 md:px-10 md:py-16">
        {lead && (
          <p className="mb-10 border-b border-hairline pb-10 text-xl leading-relaxed font-medium text-balance text-ink md:text-2xl md:leading-relaxed">
            {lead}
          </p>
        )}
        <div className="grid gap-6">
          {paragraphs.map((para, i) => (
            <p key={i} className="text-lg leading-[1.75] text-ink-body">
              {para}
            </p>
          ))}
        </div>
      </article>

      {more.length > 0 && (
        <section className="border-t border-hairline px-5 py-14 md:px-10 md:py-16 lg:px-20">
          <h2 className="tracking-display mb-8 text-2xl font-bold text-ink md:text-3xl">
            {t("readNext")}
          </h2>
          <div className="grid gap-x-6 gap-y-12 sm:grid-cols-2">
            {more.map((p, i) => (
              <JournalCard key={p.id} post={p} index={i} wide />
            ))}
          </div>
        </section>
      )}
    </>
  );
}
