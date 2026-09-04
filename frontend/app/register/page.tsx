import type { Metadata } from "next";
import { PhotoPlate } from "@/components/photo-plate";
import { RegisterForm } from "@/components/forms/register-form";

export const metadata: Metadata = { title: "Register" };

const REGISTER_PHOTO =
  "https://images.unsplash.com/photo-1571896349842-33c89424de2d?auto=format&fit=crop&w=900&q=60";

export default async function RegisterPage({
  searchParams,
}: {
  searchParams: Promise<{ tour?: string }>;
}) {
  const { tour } = await searchParams;

  return (
    <div className="grid min-h-[640px] md:grid-cols-2">
      <PhotoPlate
        src={REGISTER_PHOTO}
        alt="Pool at dusk"
        ratio="1 / 1"
        sizes="(max-width: 768px) 100vw, 50vw"
        className="hidden rounded-none md:block md:h-full"
      >
        <div className="absolute inset-x-0 bottom-0 bg-gradient-to-t from-black/45 to-transparent p-10">
          <p className="max-w-[380px] text-lg text-white">
            Your account keeps every itinerary, saved trip, and confirmation in
            one place.
          </p>
        </div>
      </PhotoPlate>

      <div className="mx-auto w-full max-w-[480px] px-5 py-16 md:px-10">
        <RegisterForm defaultTour={tour} />
      </div>
    </div>
  );
}
