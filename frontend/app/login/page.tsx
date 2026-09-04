import type { Metadata } from "next";
import { LoginForm } from "@/components/forms/login-form";

export const metadata: Metadata = { title: "Log in" };

export default function LoginPage() {
  return (
    <div className="flex min-h-[560px] items-center justify-center px-5 py-16 md:px-10 lg:px-20">
      <div className="w-full max-w-[400px] rounded-lg border border-hairline p-8">
        <LoginForm />
      </div>
    </div>
  );
}
