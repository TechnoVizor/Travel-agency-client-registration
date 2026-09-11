import type { Experience, JournalPost, Tour } from "./types";

/**
 * Local copies of the catalogue shown on the Farhaven canvas. Used as a
 * fallback so pages still render when the API is unreachable, and as the
 * source for content that has no API endpoint (destination list, journal
 * page copy, contact details).
 */

const img = (id: string) =>
  `https://images.unsplash.com/${id}?auto=format&fit=crop&w=1200&q=60`;

// Mirrors backend/internal/database/seed_viator_tours.go's viatorTourList -
// real Viator products (see that file for the sourcing note), used here only
// when the API is unreachable. Kept in sync by hand; if the sync list
// changes, update both.
export const FALLBACK_TOURS: Tour[] = [
  { id: 1, slug: "lisbon-sintra-day-trip", title: "PRIVATE Unforgettable Full Day Tour to Sintra from Lisbon", city: "Lisbon", country: "Portugal", durationDays: 1, groupType: "Private guide", category: "culture", priceCents: 17230, rating: 5.0, reviewCount: 263, featured: true, photoUrl: img("photo-1513622470522-26c3c8a854bc") },
  { id: 2, slug: "lisbon-tuk-tuk-tour", title: "3 Hour Lisbon Private Guided Tour via Tuk Tuk", city: "Lisbon", country: "Portugal", durationDays: 1, groupType: "Private guide", category: "city", priceCents: 10909, rating: 5.0, reviewCount: 130, featured: false, photoUrl: img("photo-1585208798174-6cedd86e019a") },
  { id: 3, slug: "kyoto-tea-ceremony", title: "Private Tea Ceremony and Sake Tasting in Kyoto Samurai House", city: "Kyoto", country: "Japan", durationDays: 1, groupType: "Private guide", category: "culture", priceCents: 13293, rating: 5.0, reviewCount: 189, featured: true, photoUrl: img("photo-1493976040374-85c8e12f0c0e") },
  { id: 4, slug: "kyoto-gion-walk", title: "Kyoto Gion Walk with Local: Culture & Geisha World", city: "Kyoto", country: "Japan", durationDays: 1, groupType: "Small group", category: "culture", priceCents: 2326, rating: 5.0, reviewCount: 165, featured: false, photoUrl: img("photo-1478436127897-769e1b3f0f36") },
  { id: 5, slug: "cape-town-table-mountain", title: "India Venster: sensational half-day route up Table Mountain", city: "Cape Town", country: "South Africa", durationDays: 1, groupType: "Small group", category: "mountain", priceCents: 12169, rating: 5.0, reviewCount: 154, featured: true, photoUrl: img("photo-1516426122078-c23e76319801") },
  { id: 6, slug: "cape-town-peninsula-penguins", title: "Cape Peninsula & Penguins Private Day Tour, Entrances Included", city: "Cape Town", country: "South Africa", durationDays: 1, groupType: "Private guide", category: "safari", priceCents: 24914, rating: 5.0, reviewCount: 83, featured: false, photoUrl: img("photo-1516594915697-87eb3b1c14ea") },
  { id: 7, slug: "reykjavik-glacier-adventure", title: "Glacier Adventure at Sólheimajökull Private Tour", city: "Reykjavik", country: "Iceland", durationDays: 1, groupType: "Private guide", category: "mountain", priceCents: 36363, rating: 5.0, reviewCount: 88, featured: true, photoUrl: img("photo-1504829857797-ddff29c27927") },
  { id: 8, slug: "reykjavik-jet-ski", title: "Reykjavík Bay Jet ski tour", city: "Reykjavik", country: "Iceland", durationDays: 1, groupType: "Small group", category: "beach", priceCents: 17900, rating: 5.0, reviewCount: 83, featured: false, photoUrl: img("photo-1483347756197-71ef80e95f73") },
  { id: 9, slug: "bali-cooking-class", title: "PRIVATE Authentic Balinese Cooking Class in Ubud at Putu's House", city: "Bali", country: "Indonesia", durationDays: 1, groupType: "Private guide", category: "culture", priceCents: 7500, rating: 5.0, reviewCount: 694, featured: false, photoUrl: img("photo-1507525428034-b723cf961d3e") },
  { id: 10, slug: "bali-ubud-highlights", title: "Ubud Highlights: Monkey Forest, Rice Terrace, Tirta Empul Temple", city: "Bali", country: "Indonesia", durationDays: 1, groupType: "Private guide", category: "wellness", priceCents: 7000, rating: 5.0, reviewCount: 438, featured: true, photoUrl: img("photo-1604999333679-b86d54738315") },
  { id: 11, slug: "marrakech-desert-tour", title: "Merzouga Desert 3-Day Tour from Marrakech with Camel Ride", city: "Marrakech", country: "Morocco", durationDays: 3, groupType: "Small group", category: "safari", priceCents: 11077, rating: 5.0, reviewCount: 899, featured: true, photoUrl: img("photo-1682686581362-796145f0e123") },
  { id: 12, slug: "marrakech-atlas-mountains", title: "Private Atlas Mountains and 5 Valleys Tour from Marrakech", city: "Marrakech", country: "Morocco", durationDays: 1, groupType: "Private guide", category: "mountain", priceCents: 14433, rating: 5.0, reviewCount: 195, featured: false, photoUrl: img("photo-1489493887464-892be6d1daae") },
  { id: 13, slug: "hanoi-motorbike-tour", title: "Hanoi Motorbike Tour: Hanoi Highlights & Hidden Gems", city: "Hanoi", country: "Vietnam", durationDays: 1, groupType: "Small group", category: "city", priceCents: 5700, rating: 5.0, reviewCount: 430, featured: false, photoUrl: img("photo-1718942900361-d01a1ee8d077") },
  { id: 14, slug: "hanoi-ninh-binh-day-trip", title: "Luxury Ninh Binh Full Day Tour From Hanoi", city: "Hanoi", country: "Vietnam", durationDays: 1, groupType: "Small group", category: "culture", priceCents: 7900, rating: 5.0, reviewCount: 294, featured: true, photoUrl: img("photo-1528127269322-539801943592") },
  { id: 15, slug: "cusco-horseback-moon-temple", title: "Anthropologist-Led Horseback: Moon Temple & Mysticism", city: "Cusco", country: "Peru", durationDays: 1, groupType: "Small group", category: "mountain", priceCents: 6200, rating: 5.0, reviewCount: 200, featured: false, photoUrl: img("photo-1526392060635-9d6019884377") },
  { id: 16, slug: "cusco-sacred-valley-food", title: "Food and Culture Full day Tour in the Sacred Valley", city: "Cusco", country: "Peru", durationDays: 1, groupType: "Small group", category: "culture", priceCents: 20000, rating: 5.0, reviewCount: 165, featured: false, photoUrl: img("photo-1587595431973-160d0d94add1") },
  { id: 17, slug: "queenstown-stargazing-photography", title: "AuthenticAs Star Gazing - Nightscape Portrait Photography Tour", city: "Queenstown", country: "New Zealand", durationDays: 1, groupType: "Small group", category: "mountain", priceCents: 53840, rating: 5.0, reviewCount: 70, featured: false, photoUrl: img("photo-1507699622108-4be3abd695ad") },
  { id: 18, slug: "queenstown-offroad-buggy", title: "Queenstown: Guide-Driven Off-Road Buggy Tour with Wakatipu Views", city: "Queenstown", country: "New Zealand", durationDays: 1, groupType: "Small group", category: "mountain", priceCents: 39465, rating: 5.0, reviewCount: 53, featured: true, photoUrl: img("photo-1590394360184-26846f8ae95e") },
  { id: 19, slug: "prague-guided-city-tour", title: "Best of Prague Private Tour with PersonalPragueGuide", city: "Prague", country: "Czechia", durationDays: 1, groupType: "Private guide", category: "city", priceCents: 11008, rating: 5.0, reviewCount: 146, featured: false, photoUrl: img("photo-1541849546-216549ae216d") },
  { id: 20, slug: "prague-cesky-krumlov-day-trip", title: "Český Krumlov & Holašovice UNESCO Village Small Group Day Tour", city: "Prague", country: "Czechia", durationDays: 1, groupType: "Small group", category: "culture", priceCents: 15552, rating: 5.0, reviewCount: 112, featured: false, photoUrl: img("photo-1533105079780-92b9be482077") },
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
