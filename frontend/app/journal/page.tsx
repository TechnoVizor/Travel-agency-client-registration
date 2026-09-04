import type { Metadata } from "next";
import Link from "next/link";
import { PhotoPlate } from "@/components/photo-plate";
import { getJournal } from "@/lib/catalog";

export const metadata: Metadata = { title: "Journal" };

export default async function JournalPage() {
  const posts = await getJournal();

  return (
    <div className="px-5 py-12 md:px-10 lg:px-20">
      <h1 className="text-3xl font-bold tracking-tight text-ink">Journal</h1>
      <p className="mt-1 mb-8 text-ink-muted">
        Stories, guides, and trip notes from our team.
      </p>

      <div className="grid gap-x-4 gap-y-8 sm:grid-cols-3">
        {posts.map((post) => (
          <Link key={post.id} href={`/journal/${post.slug}`} className="block">
            <PhotoPlate
              src={post.photoUrl}
              alt={post.title}
              ratio="4 / 3"
              sizes="(max-width: 768px) 100vw, 400px"
              className="transition-shadow hover:shadow-float"
            />
            <div className="pt-3">
              <div className="mb-0.5 text-[13px] text-ink-muted">
                {post.publishedOn}
              </div>
              <h3 className="mb-0.5 text-base font-semibold text-ink">
                {post.title}
              </h3>
              <p className="text-sm text-ink-muted">{post.excerpt}</p>
            </div>
          </Link>
        ))}
      </div>
    </div>
  );
}
