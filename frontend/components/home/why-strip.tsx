import { Users, MapPin, Compass, BadgeCheck } from "lucide-react";
import { Reveal } from "@/components/ui/reveal";
import { TextReveal } from "@/components/ui/text-reveal";

const POINTS = [
  {
    icon: Users,
    title: "Small groups",
    text: "Capped at ten travellers, always.",
  },
  {
    icon: MapPin,
    title: "Local guides",
    text: "People who live where you're going.",
  },
  {
    icon: Compass,
    title: "Routes we've walked",
    text: "Every itinerary tested by our own team.",
  },
  {
    icon: BadgeCheck,
    title: "No hidden detours",
    text: "No packed buses, no commission-driven stops.",
  },
];

export function WhyStrip() {
  return (
    <div className="px-5 md:px-10 lg:px-20">
      <hr className="border-hairline" />
      <Reveal className="pt-12">
        <h2 className="mb-8 text-2xl font-bold tracking-tight text-ink md:text-3xl">
          <TextReveal text="Why travel with us" />
        </h2>
        <div className="grid gap-x-6 gap-y-8 sm:grid-cols-2 lg:grid-cols-4">
          {POINTS.map(({ icon: Icon, title, text }) => (
            <div key={title}>
              <span className="mb-4 flex size-10 items-center justify-center rounded-lg border border-hairline text-ink">
                <Icon className="size-4" strokeWidth={1.75} />
              </span>
              <h3 className="text-base font-semibold text-ink">{title}</h3>
              <p className="mt-1 text-sm text-ink-muted">{text}</p>
            </div>
          ))}
        </div>
      </Reveal>
    </div>
  );
}
