import type { Metadata } from "next";
import { getTranslations } from "next-intl/server";
import { pageMeta } from "@/lib/seo";

// The profile page itself is a client component and cannot export metadata,
// so the segment layout carries it. Auth-walled: keep it out of the index.
export async function generateMetadata(): Promise<Metadata> {
  const t = await getTranslations("seo");
  const m = t.raw("profile") as { title: string; description: string };
  return pageMeta({ ...m, path: "/profile", noIndex: true });
}

export default function ProfileLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return children;
}
