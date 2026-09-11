import type { Metadata } from "next";
import { Suspense } from "react";
import { getTranslations } from "next-intl/server";
import { AuthView, AuthShellFallback } from "@/components/ui/auth-view";
import { pageMeta } from "@/lib/seo";

export async function generateMetadata(): Promise<Metadata> {
  const t = await getTranslations("seo");
  const m = t.raw("register") as { title: string; description: string };
  return pageMeta({ ...m, path: "/register", noIndex: true });
}

export default function RegisterPage() {
  return (
    <Suspense fallback={<AuthShellFallback />}>
      <AuthView initialMode="register" />
    </Suspense>
  );
}
