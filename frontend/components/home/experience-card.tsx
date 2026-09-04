import { PhotoPlate } from "@/components/photo-plate";
import type { Experience } from "@/lib/types";

export function ExperienceCard({ experience }: { experience: Experience }) {
  return (
    <article className="group">
      <PhotoPlate
        src={experience.photoUrl}
        alt={experience.title}
        ratio="4 / 5"
        sizes="(max-width: 768px) 100vw, 240px"
        className="transition-shadow group-hover:shadow-float"
      >
        {experience.isNew && (
          <span className="absolute left-3 top-3 rounded-full bg-white px-1.5 py-0.5 text-[8px] font-bold uppercase tracking-[0.32px] text-ink shadow-float">
            New
          </span>
        )}
      </PhotoPlate>
      <div className="pt-3">
        <h3 className="text-base font-semibold text-ink">{experience.title}</h3>
        <p className="text-sm text-ink-muted">{experience.location}</p>
        <p className="mt-0.5 text-sm text-ink">{experience.priceLabel}</p>
      </div>
    </article>
  );
}
