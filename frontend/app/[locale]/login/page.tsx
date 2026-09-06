import type { Metadata } from "next";
import { Suspense } from "react";
import { AuthView, AuthShellFallback } from "@/components/ui/auth-view";

export const metadata: Metadata = { title: "Log in" };

export default function LoginPage() {
  return (
    <Suspense fallback={<AuthShellFallback />}>
      <AuthView initialMode="login" />
    </Suspense>
  );
}
