import type { Metadata } from "next";
import { PhotoPlate } from "@/components/photo-plate";
import { ContactForm } from "@/components/forms/contact-form";
import { CONTACT_DETAILS } from "@/lib/seed-data";

export const metadata: Metadata = { title: "Contact" };

const CONTACT_PHOTO =
  "https://images.unsplash.com/photo-1524661135-423995f22d0b?auto=format&fit=crop&w=700&q=60";

export default function ContactPage() {
  return (
    <div className="px-5 py-12 md:px-10 lg:px-20">
      <h1 className="text-3xl font-bold tracking-tight text-ink">Contact us</h1>
      <p className="mt-1 mb-8 text-ink-muted">
        Questions about a trip, a booking, or joining as a guide.
      </p>

      <div className="grid gap-12 lg:grid-cols-[1.2fr_1fr]">
        <ContactForm />

        <div>
          <PhotoPlate
            src={CONTACT_PHOTO}
            alt="Farhaven office"
            ratio="1 / 1"
            sizes="(max-width: 1024px) 100vw, 400px"
          />
          <div className="mt-6 grid gap-4 text-sm text-ink">
            {CONTACT_DETAILS.map((detail) => (
              <div key={detail.label}>
                <strong>{detail.label}</strong>
                <br />
                {detail.value}
              </div>
            ))}
          </div>
        </div>
      </div>
    </div>
  );
}
