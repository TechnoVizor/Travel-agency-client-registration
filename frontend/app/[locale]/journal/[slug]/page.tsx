import type { Metadata } from "next";
import { Link } from "@/lib/i18n/navigation";
import { notFound } from "next/navigation";
import { ArrowLeft } from "lucide-react";
import { getTranslations } from "next-intl/server";
import { ArticleHero } from "@/components/ui/article-hero";
import { getJournalPost } from "@/lib/catalog";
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
  const [t, post] = await Promise.all([
    getTranslations("journal"),
    getJournalPost(slug),
  ]);
  if (!post) notFound();

  const paragraphs = (post.body ?? post.excerpt).split("\n\n");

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
      <div className="mx-auto max-w-[720px] px-5 pt-8 md:px-10">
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
        kicker={formatJournalDate(post.publishedAt)}
      />

      <div className="mx-auto grid max-w-[720px] gap-5 px-5 py-12 md:px-10">
        {paragraphs.map((para, i) => (
          <p key={i} className="text-base leading-relaxed text-ink-body">
            {para}
          </p>
        ))}
      </div>
    </>
  );
}
