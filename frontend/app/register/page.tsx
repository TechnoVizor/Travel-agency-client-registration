import type { Metadata } from "next";
import { Suspense } from "react";
import { AuthView, AuthShellFallback } from "@/components/ui/auth-view";

export const metadata: Metadata = { title: "Register" };

export default function RegisterPage() {
  return (
    <Suspense fallback={<AuthShellFallback />}>
      <AuthView initialMode="register" />
    </Suspense>
  );
}
