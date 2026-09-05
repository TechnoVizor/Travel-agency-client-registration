import type { Metadata } from "next";
import Link from "next/link";
import { HelpCircle } from "lucide-react";
import { Reveal } from "@/components/ui/reveal";
import { CtaBand } from "@/components/home/cta-band";
import { buttonVariants } from "@/components/ui/button";
import { cn } from "@/lib/utils";
import { HELP_FAQS, CONTACT_DETAILS } from "@/lib/seed-data";

export const metadata: Metadata = { title: "Help center" };

export default function HelpPage() {
  const email = CONTACT_DETAILS.find((d) => d.label === "Email")?.value;

  return (
    <>
      <div className="px-5 py-12 md:px-10 lg:px-20">
        <Reveal>
          <HelpCircle className="size-8 text-rausch" strokeWidth={1.7} />
          <h1 className="mt-4 text-3xl font-bold tracking-tight text-ink">Help center</h1>
          <p className="mt-1 mb-8 max-w-[600px] text-ink-muted">
            Answers to the questions we hear most. Can&apos;t find yours?
            Reach us at {email}.
          </p>
        </Reveal>

        <Reveal className="max-w-[720px]" delay={100}>
          <div className="divide-y divide-hairline border-t border-hairline">
            {HELP_FAQS.map((faq) => (
              <div key={faq.question} className="py-6">
                <h3 className="mb-2 text-base font-semibold text-ink">{faq.question}</h3>
                <p className="text-sm text-ink-body">{faq.answer}</p>
              </div>
            ))}
          </div>
        </Reveal>

        <Reveal delay={150}>
          <div className="mt-10 flex flex-wrap items-center gap-4 rounded-2xl border border-hairline bg-surface-soft/60 px-6 py-5">
            <p className="text-sm text-ink-body">
              Still stuck? Our team replies within one business day.
            </p>
            <Link href="/contact" className={cn(buttonVariants({ size: "pill" }), "ml-auto")}>
              Contact us
            </Link>
          </div>
        </Reveal>
      </div>

      <CtaBand />
    </>
  );
}
