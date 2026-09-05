import type { Metadata } from "next";
import { AuthPanel } from "@/components/ui/auth-panel";
import { RegisterForm } from "@/components/forms/register-form";

export const metadata: Metadata = { title: "Register" };

const REGISTER_PHOTO = "/auth-portrait.jpg";

export default async function RegisterPage({
  searchParams,
}: {
  searchParams: Promise<{ tour?: string }>;
}) {
  const { tour } = await searchParams;

  return (
    <div className="grid min-h-[640px] md:grid-cols-2">
      <AuthPanel
        photo={REGISTER_PHOTO}
        alt="Traveler portrait"
        caption="Your account keeps every itinerary, saved trip, and confirmation in one place."
      />

      <div className="mx-auto w-full max-w-[480px] px-5 py-16 md:px-10">
        <RegisterForm defaultTour={tour} />
      </div>
    </div>
  );
}
