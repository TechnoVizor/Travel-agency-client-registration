import type { Metadata } from "next";
import { MapPin, Users, BadgeCheck } from "lucide-react";
import { CountUp } from "@/components/ui/count-up";
import { ABOUT_STATS, ABOUT_VALUES } from "@/lib/seed-data";

export const metadata: Metadata = { title: "About" };

const ICONS = [MapPin, Users, BadgeCheck];

export default function AboutPage() {
  return (
    <div className="px-5 py-12 md:px-10 lg:px-20">
      <div className="relative mb-10 aspect-[16/7] overflow-hidden rounded-xl bg-surface-strong">
        <video
          className="absolute inset-0 size-full object-cover"
          src="https://cdn.pixabay.com/video/2023/06/28/169249-840702546_tiny.mp4"
          autoPlay
          muted
          loop
          playsInline
          preload="auto"
          aria-hidden="true"
        />

        <div className="absolute inset-0 flex flex-col justify-center gap-4 bg-gradient-to-r from-black/45 to-transparent px-8 md:px-12">
          <h1 className="max-w-xl text-3xl font-bold leading-tight tracking-tight text-white md:text-[44px]">
            We plan trips the way we&apos;d want to travel ourselves.
          </h1>
          <p className="max-w-md text-white/90">
            Farhaven started in 2014 as three friends splitting a spreadsheet
            of favorite trips. Today we design small-group and tailor-made
            itineraries, and every route is one we&apos;ve walked ourselves.
          </p>
          <p className="max-w-md text-white/90">
            No packed buses, no commission-driven detours. We cap most groups
            at ten travelers and work with local guides who live where
            you&apos;re going.
          </p>
        </div>
      </div>

      <div className="mt-12 grid gap-8 border-t border-hairline pt-12 sm:grid-cols-3">
        {ABOUT_STATS.map((stat) => (
          <div key={stat.label}>
            <div className="text-4xl font-bold text-ink">
              <CountUp value={stat.value} />
            </div>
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
