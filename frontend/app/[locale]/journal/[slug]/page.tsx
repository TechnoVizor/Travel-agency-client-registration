import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";
import { ArrowLeft } from "lucide-react";
import { getTranslations } from "next-intl/server";
import { ArticleHero } from "@/components/ui/article-hero";
import { getJournalPost } from "@/lib/catalog";
import { pageMeta, clampDescription } from "@/lib/seo";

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

  return (
    <>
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
        kicker={post.publishedOn}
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
