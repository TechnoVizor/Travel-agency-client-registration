import type { Metadata } from "next";
import { AuthPanel } from "@/components/ui/auth-panel";
import { LoginForm } from "@/components/forms/login-form";

export const metadata: Metadata = { title: "Log in" };

const LOGIN_PHOTO = "/auth-portrait.jpg";

export default function LoginPage() {
  return (
    <div className="grid min-h-[640px] md:grid-cols-2">
      <AuthPanel
        photo={LOGIN_PHOTO}
        alt="Traveler portrait"
        caption="Welcome back — your trips are right where you left them."
      />

      <div className="mx-auto flex w-full max-w-[420px] flex-col justify-center px-5 py-16 md:px-10">
        <LoginForm />
      </div>
    </div>
  );
}
