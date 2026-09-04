import Link from "next/link";
import { notFound } from "next/navigation";
import { ArrowLeft } from "lucide-react";
import { PhotoPlate } from "@/components/photo-plate";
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
    <div className="mx-auto max-w-[720px] px-5 py-12 md:px-10 lg:px-20">
      <Link
        href="/journal"
        className="mb-6 inline-flex items-center gap-1.5 text-sm text-ink"
      >
        <ArrowLeft className="size-4" />
        Back to journal
      </Link>

      <PhotoPlate
        src={post.photoUrl}
        alt={post.title}
        ratio="16 / 7"
        sizes="720px"
        priority
      />

      <div className="mt-6 mb-1 text-[13px] text-ink-muted">{post.publishedOn}</div>
      <h1 className="mb-6 text-3xl font-bold tracking-tight text-ink">
        {post.title}
      </h1>
      <p className="text-base leading-relaxed text-ink-body">{post.excerpt}</p>
    </div>
  );
}
