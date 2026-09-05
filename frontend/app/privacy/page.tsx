import type { Metadata } from "next";
import { ShieldCheck } from "lucide-react";
import { Reveal } from "@/components/ui/reveal";

export const metadata: Metadata = { title: "Privacy policy" };

const SECTIONS = [
  {
    title: "What we collect",
    text: "Your name, email, and travel preferences when you register or book, plus basic usage data (pages viewed, device type) to keep the site working well.",
  },
  {
    title: "How we use it",
    text: "To process bookings, send trip-related updates, and personalize the tours and destinations we show you. We don't sell your data to third parties.",
  },
  {
    title: "Sharing with partners",
    text: "Local guides and accommodation partners only receive the booking details needed to host your trip — never your full account information.",
  },
  {
    title: "Your rights",
    text: "You can request a copy of your data, ask us to correct it, or delete your account at any time from your profile settings or by contacting us.",
  },
  {
    title: "Cookies",
    text: "We use essential cookies to keep you signed in and lightweight analytics cookies to understand which pages are useful. You can disable non-essential cookies in your browser at any time.",
  },
];

export default function PrivacyPage() {
  return (
    <div className="px-5 py-12 md:px-10 lg:px-20">
      <Reveal>
        <ShieldCheck className="size-8 text-rausch" strokeWidth={1.7} />
        <h1 className="mt-4 text-3xl font-bold tracking-tight text-ink">Privacy policy</h1>
        <p className="mt-1 mb-8 text-ink-muted">Last updated August 2026.</p>
      </Reveal>

      <Reveal className="max-w-[720px]" delay={100}>
        <div className="divide-y divide-hairline border-t border-hairline">
          {SECTIONS.map((section) => (
            <div key={section.title} className="py-6">
              <h3 className="mb-2 text-base font-semibold text-ink">{section.title}</h3>
              <p className="text-sm text-ink-body">{section.text}</p>
            </div>
          ))}
        </div>
      </Reveal>
    </div>
  );
}
