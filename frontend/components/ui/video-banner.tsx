import { cn } from "@/lib/utils";

/**
 * A single full-bleed autoplaying video with a gradient + text overlay,
 * same treatment as the home hero (hero.tsx): a taller aspect ratio on
 * narrow screens so the overlaid text has room (16/7 is a wide, short band
 * that's under 200px tall at phone width - too short for a heading plus
 * multiple paragraphs, which then got hidden behind whatever sits below the
 * banner), and a `<source media>` pair so phones get a much smaller
 * re-encode instead of the original. Video always plays on every device -
 * `poster` just covers the moment before it does. Single clip, not a
 * carousel - about/page.tsx is the only other user right now; pull the
 * carousel bits back out of hero.tsx here too if a second one shows up.
 */
export function VideoBanner({
  videoSrc,
  mobileVideoSrc,
  posterSrc,
  className,
  children,
}: {
  videoSrc: string;
  mobileVideoSrc: string;
  posterSrc: string;
  className?: string;
  children: React.ReactNode;
}) {
  return (
    <div
      className={cn(
        "relative aspect-[4/5] overflow-hidden rounded-xl bg-surface-strong sm:aspect-[16/9] md:aspect-[16/7]",
        className,
      )}
    >
      <video
        className="absolute inset-0 size-full object-cover"
        poster={posterSrc}
        autoPlay
        muted
        loop
        playsInline
        preload="auto"
        aria-hidden="true"
      >
        <source media="(max-width: 767px)" src={mobileVideoSrc} />
        <source src={videoSrc} />
      </video>

      {children}
    </div>
  );
}
