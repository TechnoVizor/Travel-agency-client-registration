// The Viator/TripAdvisor photo CDN also serves each photo at 480x320 next to the
// 720x480 the API stores (checked live; 360x240 and below 403). Offering both
// lets a phone pull the small one for a ~200px tile instead of the full original.
// (On the live host media-cdn the small variant answers 301 to dynamic-media-cdn,
// which serves it; the browser follows that, so the srcset works the same.)
const TA_FULL = "attractions-splice-spp-720x480";
const TA_SMALL = "attractions-splice-spp-480x320";

export function tripAdvisorSrcSet(src: string): string | undefined {
  return src.includes(TA_FULL)
    ? `${src.replace(TA_FULL, TA_SMALL)} 480w, ${src} 720w`
    : undefined;
}
