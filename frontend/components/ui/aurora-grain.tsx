import { cn } from "@/lib/utils";

/**
 * Atmospheric backdrop for dark "pause" surfaces (the closing CTA, the 404
 * page): soft greyscale light bands that slowly drift, plus a fine
 * SVG-turbulence film grain. Both layers fade toward the centre so
 * overlaid copy stays clean. Kept to plain opacity (no `mix-blend`) and a
 * moderate blur so it doesn't re-composite the masked stack every frame
 * while it's on screen. Drop it as the first child of a `relative
 * overflow-hidden` dark container; it renders nothing interactive.
 */
export function AuroraGrain({ className }: { className?: string }) {
  return (
    <div
      aria-hidden
      className={cn("pointer-events-none absolute inset-0", className)}
    >
      <div
        className="absolute inset-0 overflow-hidden"
        style={{
          maskImage:
            "radial-gradient(ellipse 68% 62% at 50% 50%, transparent 12%, #000 82%)",
          WebkitMaskImage:
            "radial-gradient(ellipse 68% 62% at 50% 50%, transparent 12%, #000 82%)",
        }}
      >
        <div
          className="aurora absolute -inset-1/4 blur-2xl"
          style={{
            backgroundImage: [
              "radial-gradient(40% 52% at 24% 28%, rgba(255,255,255,0.17), transparent 70%)",
              "radial-gradient(46% 56% at 82% 22%, rgba(255,255,255,0.10), transparent 70%)",
              "radial-gradient(52% 60% at 62% 92%, rgba(255,255,255,0.08), transparent 70%)",
            ].join(","),
          }}
        />
      </div>
      <div
        className="absolute inset-0"
        style={{
          opacity: 0.09,
          backgroundImage:
            "url(\"data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='160' height='160'%3E%3Cfilter id='n'%3E%3CfeTurbulence type='fractalNoise' baseFrequency='0.85' numOctaves='2' stitchTiles='stitch'/%3E%3C/filter%3E%3Crect width='100%25' height='100%25' filter='url(%23n)'/%3E%3C/svg%3E\")",
          maskImage:
            "radial-gradient(ellipse 78% 72% at 50% 50%, rgba(0,0,0,0.35) 4%, #000 85%)",
          WebkitMaskImage:
            "radial-gradient(ellipse 78% 72% at 50% 50%, rgba(0,0,0,0.35) 4%, #000 85%)",
        }}
      />
    </div>
  );
}
