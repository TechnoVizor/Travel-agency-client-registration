// Geoapify has no hotel photos (see hotels.go), so every card wears one of a
// small curated set of stock photos in public/hotels/ (credits in CREDITS.md
// there). Served through next/image like any local asset: resized, AVIF/WebP,
// immutable-cached, no third-party request at all.
export const HOTEL_PHOTO_COUNT = 12;

// Position in the grid plus a per-city offset: neighbours never repeat within
// a page of up to HOTEL_PHOTO_COUNT cards, and two cities do not look alike.
export function hotelPhoto(city: string, index: number): string {
  let h = 0;
  for (const ch of city) h = (h * 31 + ch.charCodeAt(0)) >>> 0;
  const n = ((h + index) % HOTEL_PHOTO_COUNT) + 1;
  return `/hotels/hotel-${String(n).padStart(2, "0")}.jpg`;
}
