"use client";

import Link from "next/link";

type Destination = { city: string; detail: string; icon: string };

/**
 * Infinite marquee of destination cards. The track renders the list 3x
 * back-to-back and animates exactly -33.333% (one copy's width), so there's
 * always at least two full copies of trailing content ahead of the visible
 * window — needed so the loop stays seamless on wide viewports. Hovering
 * pauses it so it's still readable/clickable.
 */
export function DestinationCarousel({
  destinations,
}: {
  destinations: Destination[];
}) {
  const track = [...destinations, ...destinations, ...destinations];

  return (
    <div className="group/marquee relative overflow-hidden [mask-image:linear-gradient(to_right,transparent,black_6%,black_94%,transparent)]">
      <div className="flex w-max animate-marquee py-2 group-hover/marquee:[animation-play-state:paused]">
        {track.map((d, i) => (
          <Link
            key={`${d.city}-${i}`}
            href="/destinations"
            className="group mr-6 flex w-72 shrink-0 items-center gap-5 rounded-2xl border border-hairline bg-white p-6 transition-all duration-300 hover:-translate-y-1 hover:border-rausch/40"
          >
            <span className="flex size-20 shrink-0 items-center justify-center rounded-full bg-surface-soft text-5xl transition-transform duration-300 group-hover:scale-110">
              {d.icon}
            </span>
            <span className="min-w-0">
              <span className="block truncate text-lg font-semibold text-ink">
                {d.city}
              </span>
              <span className="block text-sm text-ink-muted">{d.detail}</span>
            </span>
          </Link>
        ))}
      </div>
    </div>
  );
}
