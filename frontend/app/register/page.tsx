import type { Metadata } from "next";
import { Suspense } from "react";
import { AuthView } from "@/components/ui/auth-view";

export const metadata: Metadata = { title: "Register" };

export default function RegisterPage() {
  return (
    <Suspense>
      <AuthView initialMode="register" />
    </Suspense>
  );
}
