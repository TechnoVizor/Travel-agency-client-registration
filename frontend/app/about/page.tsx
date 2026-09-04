import type { Metadata } from "next";
import { MapPin, Users, BadgeCheck } from "lucide-react";
import { ABOUT_STATS, ABOUT_VALUES } from "@/lib/seed-data";

export const metadata: Metadata = { title: "About" };

const ICONS = [MapPin, Users, BadgeCheck];

export default function AboutPage() {
  return (
    <div className="px-5 py-12 md:px-10 lg:px-20">
      <h1 className="mb-6 max-w-[680px] text-[34px] font-bold leading-tight tracking-tight text-ink">
        We plan trips the way we&apos;d want to travel ourselves.
      </h1>

      <div className="grid max-w-[900px] gap-8 sm:grid-cols-2">
        <p className="text-ink-body">
          Farhaven started in 2014 as three friends splitting a spreadsheet of
          favorite trips. Today we design small-group and tailor-made
          itineraries, and every route is one we&apos;ve walked ourselves.
        </p>
        <p className="text-ink-body">
          No packed buses, no commission-driven detours. We cap most groups at
          ten travelers and work with local guides who live where
          you&apos;re going.
        </p>
      </div>

      <div className="mt-12 grid gap-8 border-t border-hairline pt-12 sm:grid-cols-3">
        {ABOUT_STATS.map((stat) => (
          <div key={stat.label}>
            <div className="text-4xl font-bold text-ink">{stat.value}</div>
            <div className="text-sm text-ink-muted">{stat.label}</div>
          </div>
        ))}
      </div>

      <div className="mt-12 grid gap-8 sm:grid-cols-3">
        {ABOUT_VALUES.map((value, i) => {
          const Icon = ICONS[i];
          return (
            <div key={value.title}>
              <Icon className="size-7 text-rausch" strokeWidth={1.7} />
              <h3 className="mt-4 mb-1 text-lg font-semibold text-ink">
                {value.title}
              </h3>
              <p className="text-sm text-ink-muted">{value.text}</p>
            </div>
          );
        })}
      </div>
    </div>
  );
}
