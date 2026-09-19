import { useLocale } from "next-intl";
import { Link } from "@/lib/i18n/navigation";
import { PhotoPlate } from "@/components/photo-plate";
import { formatJournalDate } from "@/lib/format";
import type { JournalPost } from "@/lib/types";

export function JournalCard({
  post,
  index = 0,
  wide = false,
}: {
  post: JournalPost;
  index?: number;
  /** Card sits in a two-column row: half-width photo, shorter so it stays under the featured post. */
  wide?: boolean;
}) {
  const locale = useLocale();
  return (
    <Link
      href={`/journal/${post.slug}`}
      className="reveal-up group block"
      style={{ animationDelay: `${index * 80}ms` }}
    >
      <PhotoPlate
        src={post.photoUrl}
        alt={post.title}
        ratio={wide ? "16 / 10" : "4 / 3"}
        sizes={wide ? "(max-width: 640px) 100vw, 50vw" : "(max-width: 768px) 100vw, 400px"}
        className="transition duration-300 ease-out group-hover:-translate-y-1 group-hover:shadow-float"
      />
      <div className="pt-4">
        <div className="mb-1 text-[13px] text-ink-muted">
          {formatJournalDate(post.publishedAt, locale)}
        </div>
        <h3 className="mb-1.5 text-lg leading-snug font-semibold text-ink decoration-1 underline-offset-4 group-hover:underline">
          {post.title}
        </h3>
        <p className="line-clamp-2 text-sm leading-relaxed text-ink-muted">
          {post.excerpt}
        </p>
      </div>
    </Link>
  );
}

/** Latest post, shown large above the grid on /journal. */
export function JournalFeatured({ post }: { post: JournalPost }) {
  const locale = useLocale();
  return (
    <Link
      href={`/journal/${post.slug}`}
      className="reveal-up group grid items-center gap-6 lg:grid-cols-12 lg:gap-14"
    >
      <PhotoPlate
        src={post.photoUrl}
        alt={post.title}
        ratio="16 / 10"
        priority
        sizes="(max-width: 1024px) 100vw, 58vw"
        className="transition duration-300 ease-out group-hover:-translate-y-1 group-hover:shadow-float lg:col-span-7"
      />
      <div className="lg:col-span-5">
        <div className="mb-3 text-sm text-ink-muted">
          {formatJournalDate(post.publishedAt, locale)}
        </div>
        <h2 className="tracking-display mb-4 text-3xl font-bold text-balance text-ink decoration-2 underline-offset-8 group-hover:underline md:text-4xl">
          {post.title}
        </h2>
        <p className="max-w-md text-lg leading-relaxed text-ink-muted">
          {post.excerpt}
        </p>
      </div>
    </Link>
  );
}
