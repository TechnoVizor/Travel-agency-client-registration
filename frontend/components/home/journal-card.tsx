import { Link } from "@/lib/i18n/navigation";
import { PhotoPlate } from "@/components/photo-plate";
import { formatJournalDate } from "@/lib/format";
import type { JournalPost } from "@/lib/types";

export function JournalCard({
  post,
  index = 0,
}: {
  post: JournalPost;
  index?: number;
}) {
  return (
    <Link
      href={`/journal/${post.slug}`}
      className="reveal-up group block"
      style={{ animationDelay: `${index * 80}ms` }}
    >
      <PhotoPlate
        src={post.photoUrl}
        alt={post.title}
        ratio="4 / 3"
        sizes="(max-width: 768px) 100vw, 400px"
        className="transition duration-300 ease-out group-hover:-translate-y-1 group-hover:shadow-float"
      />
      <div className="pt-3">
        <div className="mb-0.5 text-[13px] text-ink-muted">{formatJournalDate(post.publishedAt)}</div>
        <h3 className="mb-0.5 text-base font-semibold text-ink">{post.title}</h3>
        <p className="text-sm text-ink-muted">{post.excerpt}</p>
      </div>
    </Link>
  );
}
