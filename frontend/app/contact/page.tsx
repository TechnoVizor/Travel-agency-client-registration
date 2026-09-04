import type { Metadata } from "next";
import Image from "next/image";
import { NearbyMap } from "@/components/home/nearby-map";
import { ContactForm } from "@/components/forms/contact-form";
import { CONTACT_DETAILS } from "@/lib/seed-data";

export const metadata: Metadata = { title: "Contact" };

export default function ContactPage() {
  return (
    <div className="relative px-5 py-12 md:px-10 lg:px-20">
      <div className="pointer-events-none absolute inset-0 -z-10">
        <Image
          src="https://cdn.pixabay.com/photo/2025/07/15/05/56/nature-9715215_1280.jpg"
          alt=""
          fill
          priority
          className="object-cover"
        />
      </div>

      <div className="grid gap-12 lg:grid-cols-[1.2fr_1fr]">
        <div className="max-w-[540px] rounded-2xl border border-hairline bg-canvas p-6 shadow-float md:p-8">
          <h1 className="text-3xl font-bold tracking-tight text-ink">Contact us</h1>
          <p className="mt-1 mb-8 text-ink-muted">
            Questions about a trip, a booking, or joining as a guide.
          </p>
          <ContactForm />
        </div>

        <div>
          <NearbyMap className="h-[400px] md:h-[400px]" />
          <div className="mt-6 rounded-xl bg-gradient-to-r from-black/60 to-black/30 p-6">
            <div className="grid gap-4 text-sm">
              {CONTACT_DETAILS.map((detail) => (
                <div key={detail.label}>
                  <strong className="font-semibold text-white">{detail.label}</strong>
                  <br />
                  <span className="text-white/90">{detail.value}</span>
                </div>
              ))}
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
