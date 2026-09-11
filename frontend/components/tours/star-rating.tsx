import { Star } from "lucide-react";
import { cn } from "@/lib/utils";

/**
 * Read-only star row that renders fractional fill, so a 4.5 (or the raw
 * 4.73 average) shows a real half / partial star rather than rounding.
 * Each star layers a clipped filled copy over an empty base.
 */
export function StarRating({
  value,
  size = "size-3.5",
  className,
}: {
  value: number;
  /** Tailwind size-* utility applied to each star. */
  size?: string;
  className?: string;
}) {
  return (
    <span className={cn("inline-flex gap-0.5", className)} aria-hidden>
      {[0, 1, 2, 3, 4].map((i) => {
        const fill = Math.max(0, Math.min(1, value - i));
        return (
          <span key={i} className={cn("relative shrink-0", size)}>
            <Star className={cn(size, "text-ink-muted-soft")} />
            {fill > 0 && (
              <span
                className="absolute inset-y-0 left-0 overflow-hidden"
                style={{ width: `${fill * 100}%` }}
              >
                <Star className={cn(size, "fill-ink text-ink")} />
              </span>
            )}
          </span>
        );
      })}
    </span>
  );
}
