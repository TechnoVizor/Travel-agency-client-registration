import { PhotoPlate } from "@/components/photo-plate";
import { cn } from "@/lib/utils";
import type { Experience } from "@/lib/types";

// The bento grid mixes tile sizes across 8 slots: two big 2x2 feature tiles,
// one tall, one wide, the rest plain 1x1.
const BENTO_SPAN = [
  "sm:col-span-2 sm:row-span-2",
  "",
  "sm:row-span-2",
  "sm:col-span-2",
  "",
  "sm:col-span-2 sm:row-span-2",
  "",
  "",
];

export function ExperienceCard({
  experience,
  index,
  newLabel,
}: {
  experience: Experience;
  index: number;
  newLabel: string;
}) {
  return (
    <article
      className={cn("reveal-up", BENTO_SPAN[index % BENTO_SPAN.length])}
      style={{ animationDelay: `${(index % 4) * 80}ms` }}
    >
      <PhotoPlate
        src={experience.photoUrl}
        alt={experience.title}
        sizes="(max-width: 768px) 100vw, 480px"
        className="h-full w-full rounded-2xl"
      >
        <div className="absolute inset-0 bg-gradient-to-t from-black/75 via-black/10 to-transparent" />

        {experience.isNew && (
          <span className="absolute left-3 top-3 rounded-full bg-popover px-1.5 py-0.5 text-[8px] font-bold uppercase tracking-[0.32px] text-ink shadow-float">
            {newLabel}
          </span>
        )}

        <div className="absolute inset-x-0 bottom-0 p-4 text-white">
          <h3 className="text-base font-semibold">{experience.title}</h3>
          <p className="text-sm text-white/80">{experience.location}</p>
          <p className="mt-0.5 text-sm text-white/90">{experience.priceLabel}</p>
        </div>
      </PhotoPlate>
    </article>
  );
}
