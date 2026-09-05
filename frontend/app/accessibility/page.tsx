import type { Metadata } from "next";
import { Accessibility as AccessibilityIcon } from "lucide-react";
import { Reveal } from "@/components/ui/reveal";
import { CONTACT_DETAILS } from "@/lib/seed-data";

export const metadata: Metadata = { title: "Accessibility" };

export default function AccessibilityPage() {
  const email = CONTACT_DETAILS.find((d) => d.label === "Email")?.value;

  return (
    <div className="px-5 py-12 md:px-10 lg:px-20">
      <Reveal>
        <AccessibilityIcon className="size-8 text-rausch" strokeWidth={1.7} />
        <h1 className="mt-4 text-3xl font-bold tracking-tight text-ink">Accessibility</h1>
      </Reveal>

      <Reveal delay={100}>
        <div className="mt-6 grid max-w-[720px] gap-6 text-ink-body">
          <p>
            We want everyone to be able to browse tours, read the journal, and
            book a trip on this site, regardless of ability. We work toward
            conformance with WCAG 2.1 level AA across our pages — keyboard
            navigation, sufficient color contrast, and screen-reader-friendly
            markup.
          </p>
          <p>
            This is an ongoing effort. If you run into a page or feature that
            isn&apos;t accessible to you, we want to know so we can fix it.
          </p>
          <p>
            Reach us at <span className="font-medium text-ink">{email}</span>{" "}
            with the page and a description of the issue, and we&apos;ll get
            back to you.
          </p>
        </div>
      </Reveal>
    </div>
  );
}
