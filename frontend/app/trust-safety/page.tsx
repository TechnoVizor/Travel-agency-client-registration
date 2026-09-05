import type { Metadata } from "next";
import { ShieldCheck, Lock, PhoneCall, Star } from "lucide-react";
import { Reveal } from "@/components/ui/reveal";
import { CtaBand } from "@/components/home/cta-band";
import { TRUST_PILLARS } from "@/lib/seed-data";

export const metadata: Metadata = { title: "Trust & safety" };

const ICONS = [ShieldCheck, Lock, PhoneCall, Star];

export default function TrustSafetyPage() {
  return (
    <>
      <div className="px-5 py-12 md:px-10 lg:px-20">
        <Reveal>
          <h1 className="mb-6 max-w-[680px] text-[34px] font-bold leading-tight tracking-tight text-ink">
            Trust & safety
          </h1>
          <p className="max-w-[600px] text-ink-body">
            We put the same checks in place we&apos;d want as travelers
            ourselves — vetted guides, secure payments, and someone
            reachable at any hour while you&apos;re on a trip.
          </p>
        </Reveal>

        <Reveal delay={100}>
          <div className="mt-12 grid gap-8 border-t border-hairline pt-12 sm:grid-cols-2">
            {TRUST_PILLARS.map((pillar, i) => {
              const Icon = ICONS[i];
              return (
                <div key={pillar.title}>
                  <Icon className="size-7 text-rausch" strokeWidth={1.7} />
                  <h3 className="mt-4 mb-1 text-lg font-semibold text-ink">
                    {pillar.title}
                  </h3>
                  <p className="text-sm text-ink-muted">{pillar.text}</p>
                </div>
              );
            })}
          </div>
        </Reveal>
      </div>

      <CtaBand />
    </>
  );
}
