import Link from "next/link";
import { PhotoPlate } from "@/components/photo-plate";
import type { JournalPost } from "@/lib/types";

export function JournalCard({ post }: { post: JournalPost }) {
  return (
    <Link href={`/journal/${post.slug}`} className="reveal-up block">
      <PhotoPlate
        src={post.photoUrl}
        alt={post.title}
        ratio="4 / 3"
        sizes="(max-width: 768px) 100vw, 400px"
        className="transition-shadow hover:shadow-float"
      />
      <div className="pt-3">
        <div className="mb-0.5 text-[13px] text-ink-muted">{post.publishedOn}</div>
        <h3 className="mb-0.5 text-base font-semibold text-ink">{post.title}</h3>
        <p className="text-sm text-ink-muted">{post.excerpt}</p>
      </div>
    </Link>
  );
}
