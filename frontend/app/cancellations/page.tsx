import type { Metadata } from "next";
import { CalendarCheck, CalendarClock, CalendarX } from "lucide-react";
import { Reveal } from "@/components/ui/reveal";
import { CtaBand } from "@/components/home/cta-band";
import { CANCELLATION_TIERS } from "@/lib/seed-data";

export const metadata: Metadata = { title: "Cancellation options" };

const ICONS = [CalendarCheck, CalendarClock, CalendarX];

export default function CancellationsPage() {
  return (
    <>
      <div className="px-5 py-12 md:px-10 lg:px-20">
        <Reveal>
          <h1 className="text-3xl font-bold tracking-tight text-ink">Cancellation options</h1>
          <p className="mt-1 mb-8 max-w-[600px] text-ink-muted">
            How much of your payment is refunded depends on how close to
            departure you cancel.
          </p>
        </Reveal>

        <Reveal delay={100}>
          <div className="grid max-w-[900px] gap-6 sm:grid-cols-3">
            {CANCELLATION_TIERS.map((tier, i) => {
              const Icon = ICONS[i];
              return (
                <div
                  key={tier.window}
                  className="rounded-xl border border-hairline p-5 transition-shadow hover:shadow-float"
                >
                  <Icon className="size-6 text-rausch" strokeWidth={1.7} />
                  <div className="mt-3 text-sm font-medium text-ink-muted">{tier.window}</div>
                  <div className="mt-1 mb-2 text-xl font-bold text-ink">{tier.refund}</div>
                  <p className="text-sm text-ink-body">{tier.detail}</p>
                </div>
              );
            })}
          </div>
        </Reveal>

        <Reveal delay={150}>
          <p className="mt-10 max-w-[600px] text-sm text-ink-muted">
            Instead of cancelling, most trips can be rescheduled once for
            free up to 30 days before departure — contact us and we&apos;ll
            move your booking to a new date at no extra cost.
          </p>
        </Reveal>
      </div>

      <CtaBand />
    </>
  );
}
