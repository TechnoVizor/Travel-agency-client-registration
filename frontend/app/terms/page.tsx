import type { Metadata } from "next";
import { FileText } from "lucide-react";
import { Reveal } from "@/components/ui/reveal";

export const metadata: Metadata = { title: "Terms of service" };

const SECTIONS = [
  {
    title: "Bookings",
    text: "A booking is confirmed once your deposit is received. Prices are per person and may change until the deposit is paid, but are locked in after confirmation.",
  },
  {
    title: "Payments",
    text: "The remaining balance is due 30 days before departure unless stated otherwise. We accept major cards; payments are processed by PCI-compliant third parties.",
  },
  {
    title: "Cancellations & changes",
    text: "Refund amounts depend on how close to departure you cancel — see our Cancellation options page for the exact windows.",
  },
  {
    title: "Traveler conduct",
    text: "Travelers are expected to follow guide instructions and local laws. We reserve the right to remove a traveler from a trip without refund for unsafe or disruptive behavior.",
  },
  {
    title: "Liability",
    text: "We work with vetted local operators but aren't liable for delays, weather, or third-party service disruptions outside our control. Travel insurance is strongly recommended.",
  },
  {
    title: "Changes to these terms",
    text: "We may update these terms occasionally; the version in effect at the time of your booking applies to that trip.",
  },
];

export default function TermsPage() {
  return (
    <div className="px-5 py-12 md:px-10 lg:px-20">
      <Reveal>
        <FileText className="size-8 text-rausch" strokeWidth={1.7} />
        <h1 className="mt-4 text-3xl font-bold tracking-tight text-ink">Terms of service</h1>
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
