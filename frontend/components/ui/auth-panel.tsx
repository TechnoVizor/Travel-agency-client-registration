/**
 * The "focus box" side panel for the auth pages: a travel portrait shown
 * fully blurred and dimmed, with one sharp rectangular window cut back
 * into it over the subject's face, a film-grain overlay and an overlapping
 * poster headline. Hidden below md. Drop it as one column of a two-column
 * auth layout. Uses a plain <img>, it's a decorative backdrop and the
 * Next image optimizer is skipped on purpose.
 */
export function AuthPanel({
  photo,
  alt = "",
  headline = ["Blurred world,", "clear plan."],
  caption,
}: {
  photo: string;
  alt?: string;
  headline?: [string, string];
  caption?: string;
}) {
  // top / right / bottom / left, the sharp window framing the subject's
  // face in the upper-left, so the headline below stays clear of it.
  const windowInset = { top: "9%", right: "46%", bottom: "42%", left: "14%" };
  const clip = `inset(${windowInset.top} ${windowInset.right} ${windowInset.bottom} ${windowInset.left})`;

  return (
    <div className="relative hidden overflow-hidden bg-surface-inverse md:block">
      {/* eslint-disable-next-line @next/next/no-img-element */}
      <img
        src={photo}
        alt=""
        aria-hidden
        fetchPriority="high"
        decoding="async"
        className="absolute inset-0 size-full object-cover"
        style={{ filter: "blur(16px) brightness(0.55) contrast(1.03)" }}
      />
      {/* eslint-disable-next-line @next/next/no-img-element */}
      <img
        src={photo}
        alt={alt}
        decoding="async"
        className="absolute inset-0 size-full object-cover"
        style={{ clipPath: clip }}
      />
      <div
        aria-hidden
        className="absolute border border-white/25"
        style={windowInset}
      />
      <div
        aria-hidden
        className="absolute inset-0 mix-blend-soft-light"
        style={{
          opacity: 0.5,
          backgroundImage:
            "url(\"data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='160' height='160'%3E%3Cfilter id='n'%3E%3CfeTurbulence type='fractalNoise' baseFrequency='0.85' numOctaves='2' stitchTiles='stitch'/%3E%3C/filter%3E%3Crect width='100%25' height='100%25' filter='url(%23n)'/%3E%3C/svg%3E\")",
        }}
      />
      <div
        aria-hidden
        className="absolute inset-x-0 bottom-0 h-1/2"
        style={{
          backgroundImage:
            "linear-gradient(to top, rgba(0,0,0,0.65), transparent)",
        }}
      />
      <div className="absolute inset-x-0 bottom-0 flex flex-col p-12 lg:p-16">
        <p className="tracking-display text-4xl font-bold leading-[1.05] text-white lg:text-5xl">
          {headline[0]}
          <br />
          {headline[1]}
        </p>
        {caption && (
          <p className="mt-5 max-w-[320px] text-sm text-white/60">{caption}</p>
        )}
      </div>
    </div>
  );
}
