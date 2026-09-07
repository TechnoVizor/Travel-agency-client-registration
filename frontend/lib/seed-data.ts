import type { Experience, JournalPost, Tour } from "./types";

/**
 * Local copies of the catalogue shown on the Farhaven canvas. Used as a
 * fallback so pages still render when the API is unreachable, and as the
 * source for content that has no API endpoint (destination list, journal
 * page copy, contact details).
 */

const img = (id: string) =>
  `https://images.unsplash.com/${id}?auto=format&fit=crop&w=1200&q=60`;

export const FALLBACK_TOURS: Tour[] = [
  { id: 1, slug: "bali-beach-retreat", title: "Bali beach retreat", country: "Indonesia", durationDays: 7, groupType: "Small group", category: "beach", priceCents: 124000, rating: 4.92, featured: true, photoUrl: img("photo-1507525428034-b723cf961d3e") },
  { id: 2, slug: "kyoto-temple-trail", title: "Kyoto temple trail", country: "Japan", durationDays: 6, groupType: "Private guide", category: "culture", priceCents: 168000, rating: 4.87, featured: true, photoUrl: img("photo-1493976040374-85c8e12f0c0e") },
  { id: 3, slug: "swiss-alps-trek", title: "Swiss Alps trek", country: "Switzerland", durationDays: 5, groupType: "Active", category: "mountain", priceCents: 195000, rating: 4.79, featured: false, photoUrl: img("photo-1530122037265-a5f1f91d3b99") },
  { id: 4, slug: "marrakech-medina", title: "Marrakech medina", country: "Morocco", durationDays: 4, groupType: "Small group", category: "culture", priceCents: 86000, rating: 4.83, featured: false, photoUrl: img("photo-1489493887464-892be6d1daae") },
  { id: 5, slug: "santorini-caldera", title: "Santorini caldera", country: "Greece", durationDays: 6, groupType: "Couples", category: "wellness", priceCents: 142000, rating: 4.95, featured: true, photoUrl: img("photo-1533105079780-92b9be482077") },
  { id: 6, slug: "lisbon-coastal-drive", title: "Lisbon coastal drive", country: "Portugal", durationDays: 5, groupType: "Self-drive", category: "beach", priceCents: 99000, rating: 4.71, featured: false, photoUrl: img("photo-1513622470522-26c3c8a854bc") },
  { id: 7, slug: "prague-old-town-walk", title: "Prague old town walk", country: "Czechia", durationDays: 4, groupType: "Small group", category: "city", priceCents: 78000, rating: 4.81, featured: false, photoUrl: img("photo-1541849546-216549ae216d") },
  { id: 8, slug: "cape-town-safari", title: "Cape Town safari", country: "South Africa", durationDays: 8, groupType: "Guided", category: "safari", priceCents: 268000, rating: 4.9, featured: true, photoUrl: img("photo-1516426122078-c23e76319801") },
  { id: 9, slug: "new-york-city-lights", title: "New York city lights", country: "United States", durationDays: 5, groupType: "Self-guided", category: "city", priceCents: 158000, rating: 4.68, featured: false, photoUrl: img("photo-1496442226666-8d4d0e62e6e9") },
  { id: 10, slug: "sydney-harbour-cruise", title: "Sydney harbour cruise", country: "Australia", durationDays: 6, groupType: "Couples", category: "beach", priceCents: 189000, rating: 4.86, featured: false, photoUrl: img("photo-1506973035872-a4ec16b8e8d9") },
  { id: 11, slug: "lisbon-tram-and-tiles", title: "Lisbon tram and tiles", country: "Portugal", durationDays: 3, groupType: "Small group", category: "city", priceCents: 54000, rating: 4.74, featured: false, photoUrl: img("photo-1585208798174-6cedd86e019a") },
  { id: 12, slug: "kyoto-autumn-gardens", title: "Kyoto autumn gardens", country: "Japan", durationDays: 4, groupType: "Private guide", category: "culture", priceCents: 132000, rating: 4.9, featured: false, photoUrl: img("photo-1478436127897-769e1b3f0f36") },
  { id: 13, slug: "cape-town-winelands", title: "Cape Town winelands", country: "South Africa", durationDays: 4, groupType: "Couples", category: "wellness", priceCents: 118000, rating: 4.85, featured: false, photoUrl: img("photo-1516594915697-87eb3b1c14ea") },
  { id: 14, slug: "reykjavik-ring-road", title: "Reykjavik ring road", country: "Iceland", durationDays: 8, groupType: "Self-drive", category: "mountain", priceCents: 224000, rating: 4.88, featured: true, photoUrl: img("photo-1504829857797-ddff29c27927") },
  { id: 15, slug: "reykjavik-golden-circle", title: "Reykjavik golden circle", country: "Iceland", durationDays: 4, groupType: "Small group", category: "wellness", priceCents: 96000, rating: 4.77, featured: false, photoUrl: img("photo-1483347756197-71ef80e95f73") },
  { id: 16, slug: "bali-ubud-highlands", title: "Bali Ubud highlands", country: "Indonesia", durationDays: 5, groupType: "Small group", category: "mountain", priceCents: 88000, rating: 4.83, featured: false, photoUrl: img("photo-1604999333679-b86d54738315") },
  { id: 17, slug: "marrakech-desert-nights", title: "Marrakech desert nights", country: "Morocco", durationDays: 5, groupType: "Small group", category: "safari", priceCents: 112000, rating: 4.86, featured: false, photoUrl: img("photo-1682686581362-796145f0e123") },
  { id: 18, slug: "hanoi-old-quarter-food", title: "Hanoi old quarter food", country: "Vietnam", durationDays: 4, groupType: "Small group", category: "culture", priceCents: 62000, rating: 4.8, featured: false, photoUrl: img("photo-1718942900361-d01a1ee8d077") },
  { id: 19, slug: "hanoi-to-halong-bay", title: "Hanoi to Halong Bay", country: "Vietnam", durationDays: 3, groupType: "Small group", category: "beach", priceCents: 71000, rating: 4.84, featured: false, photoUrl: img("photo-1528127269322-539801943592") },
  { id: 20, slug: "cusco-sacred-valley", title: "Cusco sacred valley", country: "Peru", durationDays: 7, groupType: "Guided", category: "culture", priceCents: 176000, rating: 4.91, featured: true, photoUrl: img("photo-1526392060635-9d6019884377") },
  { id: 21, slug: "cusco-inca-trail", title: "Cusco Inca Trail", country: "Peru", durationDays: 5, groupType: "Active", category: "mountain", priceCents: 149000, rating: 4.89, featured: false, photoUrl: img("photo-1587595431973-160d0d94add1") },
  { id: 22, slug: "queenstown-alpine-week", title: "Queenstown alpine week", country: "New Zealand", durationDays: 6, groupType: "Active", category: "mountain", priceCents: 198000, rating: 4.82, featured: false, photoUrl: img("photo-1507699622108-4be3abd695ad") },
  { id: 23, slug: "queenstown-lake-wanaka", title: "Queenstown and Lake Wanaka", country: "New Zealand", durationDays: 4, groupType: "Couples", category: "wellness", priceCents: 121000, rating: 4.78, featured: false, photoUrl: img("photo-1590394360184-26846f8ae95e") },
  { id: 24, slug: "havana-classic-cars", title: "Havana classic cars", country: "Cuba", durationDays: 5, groupType: "Small group", category: "city", priceCents: 104000, rating: 4.7, featured: false, photoUrl: img("photo-1500759285222-a95626b934cb") },
  { id: 25, slug: "havana-vinales-valley", title: "Havana and Vinales valley", country: "Cuba", durationDays: 4, groupType: "Small group", category: "culture", priceCents: 92000, rating: 4.75, featured: false, photoUrl: img("photo-1621458036159-7291e0932296") },
];

export const FALLBACK_EXPERIENCES: Experience[] = [
  { id: 1, slug: "sunset-dhow-cruise", title: "Sunset dhow cruise", location: "Zanzibar", priceLabel: "$68 person", isNew: true, photoUrl: img("photo-1500375592092-40eb2168fd21") },
  { id: 2, slug: "pasta-making-class", title: "Pasta making class", location: "Bologna", priceLabel: "$54 person", isNew: true, photoUrl: img("photo-1473093295043-cdd812d0e601") },
  { id: 3, slug: "sahara-stargazing-camp", title: "Sahara stargazing camp", location: "Merzouga", priceLabel: "$120 person", isNew: false, photoUrl: img("photo-1509316785289-025f5b846b35") },
  { id: 4, slug: "fjord-kayak-tour", title: "Fjord kayak tour", location: "Bergen", priceLabel: "$95 person", isNew: false, photoUrl: img("photo-1544551763-46a013bb70d5") },
  { id: 5, slug: "night-market-food-crawl", title: "Night market food crawl", location: "Bangkok", priceLabel: "$42 person", isNew: true, photoUrl: img("photo-1504674900247-0877df9cc836") },
  { id: 6, slug: "alpine-via-ferrata-climb", title: "Alpine via ferrata climb", location: "Chamonix", priceLabel: "$110 person", isNew: false, photoUrl: img("photo-1522163182402-834f871fd851") },
  { id: 7, slug: "coastal-cliff-paragliding", title: "Coastal cliff paragliding", location: "Algarve", priceLabel: "$135 person", isNew: true, photoUrl: img("photo-1779223853243-d70d2bc67112") },
  { id: 8, slug: "vineyard-sunset-tasting", title: "Vineyard sunset tasting", location: "Tuscany", priceLabel: "$78 person", isNew: false, photoUrl: img("photo-1506377247377-2a5b3b417ebb") },
];

export const FALLBACK_JOURNAL: JournalPost[] = [
  { id: 1, slug: "best-time-to-visit-the-greek-islands", title: "Best time to visit the Greek islands", publishedAt: "2026-08-12", excerpt: "Shoulder-season crowds are thinner and the light is better for photos.", photoUrl: img("photo-1519046904884-53103b34b206") },
  { id: 2, slug: "packing-light-for-a-two-week-trip", title: "Packing light for a two-week trip", publishedAt: "2026-07-28", excerpt: "One carry-on, three outfits you can mix, and a packable rain shell.", photoUrl: img("photo-1553531384-cc64ac80f931") },
  { id: 3, slug: "inside-our-kyoto-small-group-trail", title: "Inside our Kyoto small-group trail", publishedAt: "2026-07-09", excerpt: "Why we cap this trip at eight travelers and start before sunrise.", photoUrl: img("photo-1528164344705-47542687000d") },
];
