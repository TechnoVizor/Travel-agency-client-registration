import Link from "next/link";
import { notFound } from "next/navigation";
import { ArrowLeft } from "lucide-react";
import { ArticleHero } from "@/components/ui/article-hero";
import { getJournalPost } from "@/lib/catalog";

export default async function JournalPostPage({
  params,
}: {
  params: Promise<{ slug: string }>;
}) {
  const { slug } = await params;
  const post = await getJournalPost(slug);
  if (!post) notFound();

  return (
    <>
      <div className="mx-auto max-w-[720px] px-5 pt-8 md:px-10">
        <Link
          href="/journal"
          className="inline-flex items-center gap-1.5 text-sm text-ink"
        >
          <ArrowLeft className="size-4" />
          Back to journal
        </Link>
      </div>

      <ArticleHero
        photo={post.photoUrl}
        title={post.title}
        kicker={post.publishedOn}
      />

      <div className="mx-auto max-w-[720px] px-5 py-12 md:px-10">
        <p className="text-base leading-relaxed text-ink-body">{post.excerpt}</p>
      </div>
    </>
  );
}
