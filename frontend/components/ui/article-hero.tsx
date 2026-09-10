/**
 * Full-bleed "focus box" hero for journal articles and tour pages: the
 * cover photo blurred and dimmed edge to edge, with one sharp vertical
 * window cut back into it, a film-grain overlay and a small kicker + the
 * title over the bottom. Uses a plain <img> on purpose (decorative
 * backdrop).
 */
export function ArticleHero({
  photo,
  title,
  kicker,
}: {
  photo: string;
  title: string;
  kicker: string;
}) {
  const windowInset = { top: "10%", right: "58%", bottom: "34%", left: "10%" };
  const clip = `inset(${windowInset.top} ${windowInset.right} ${windowInset.bottom} ${windowInset.left})`;

  return (
    <div
      className="relative overflow-hidden bg-surface-inverse"
      style={{ minHeight: "clamp(360px, 54vh, 580px)" }}
    >
      {/* eslint-disable-next-line @next/next/no-img-element */}
      <img
        src={photo}
        alt=""
        aria-hidden
        fetchPriority="high"
        decoding="async"
        className="absolute inset-0 size-full object-cover"
        style={{ filter: "blur(18px) brightness(0.5) contrast(1.03)" }}
      />
      {/* eslint-disable-next-line @next/next/no-img-element */}
      <img
        src={photo}
        alt={title}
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
        className="absolute inset-x-0 bottom-0 h-2/3"
        style={{
          backgroundImage:
            "linear-gradient(to top, rgba(0,0,0,0.7), transparent)",
        }}
      />
      <div className="absolute inset-x-0 bottom-0 mx-auto max-w-[1100px] px-6 pb-10 md:px-10 md:pb-14">
        <p className="mb-3 font-mono text-xs tracking-wider text-white/55">
          {kicker}
        </p>
        <h1 className="tracking-display max-w-3xl text-3xl font-bold text-balance text-white md:text-5xl">
          {title}
        </h1>
      </div>
    </div>
  );
}
