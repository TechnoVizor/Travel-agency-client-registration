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
  { id: 1, slug: "bali-beach-retreat", title: "Bali beach retreat", country: "Indonesia", durationDays: 7, groupType: "Small group", priceCents: 124000, rating: 4.92, featured: true, photoUrl: img("photo-1507525428034-b723cf961d3e") },
  { id: 2, slug: "kyoto-temple-trail", title: "Kyoto temple trail", country: "Japan", durationDays: 6, groupType: "Private guide", priceCents: 168000, rating: 4.87, featured: true, photoUrl: img("photo-1493976040374-85c8e12f0c0e") },
  { id: 3, slug: "swiss-alps-trek", title: "Swiss Alps trek", country: "Switzerland", durationDays: 5, groupType: "Active", priceCents: 195000, rating: 4.79, featured: false, photoUrl: img("photo-1530122037265-a5f1f91d3b99") },
  { id: 4, slug: "marrakech-medina", title: "Marrakech medina", country: "Morocco", durationDays: 4, groupType: "Small group", priceCents: 86000, rating: 4.83, featured: false, photoUrl: img("photo-1489493887464-892be6d1daae") },
  { id: 5, slug: "santorini-caldera", title: "Santorini caldera", country: "Greece", durationDays: 6, groupType: "Couples", priceCents: 142000, rating: 4.95, featured: true, photoUrl: img("photo-1533105079780-92b9be482077") },
  { id: 6, slug: "lisbon-coastal-drive", title: "Lisbon coastal drive", country: "Portugal", durationDays: 5, groupType: "Self-drive", priceCents: 99000, rating: 4.71, featured: false, photoUrl: img("photo-1513622470522-26c3c8a854bc") },
  { id: 7, slug: "prague-old-town-walk", title: "Prague old town walk", country: "Czechia", durationDays: 4, groupType: "Small group", priceCents: 78000, rating: 4.81, featured: false, photoUrl: img("photo-1541849546-216549ae216d") },
  { id: 8, slug: "cape-town-safari", title: "Cape Town safari", country: "South Africa", durationDays: 8, groupType: "Guided", priceCents: 268000, rating: 4.9, featured: true, photoUrl: img("photo-1516426122078-c23e76319801") },
  { id: 9, slug: "new-york-city-lights", title: "New York city lights", country: "United States", durationDays: 5, groupType: "Self-guided", priceCents: 158000, rating: 4.68, featured: false, photoUrl: img("photo-1496442226666-8d4d0e62e6e9") },
  { id: 10, slug: "sydney-harbour-cruise", title: "Sydney harbour cruise", country: "Australia", durationDays: 6, groupType: "Couples", priceCents: 189000, rating: 4.86, featured: false, photoUrl: img("photo-1506973035872-a4ec16b8e8d9") },
];

export const FALLBACK_EXPERIENCES: Experience[] = [
  { id: 1, slug: "sunset-dhow-cruise", title: "Sunset dhow cruise", location: "Zanzibar", priceLabel: "$68 person", isNew: true, photoUrl: img("photo-1500375592092-40eb2168fd21") },
  { id: 2, slug: "pasta-making-class", title: "Pasta making class", location: "Bologna", priceLabel: "$54 person", isNew: true, photoUrl: img("photo-1473093295043-cdd812d0e601") },
  { id: 3, slug: "sahara-stargazing-camp", title: "Sahara stargazing camp", location: "Merzouga", priceLabel: "$120 person", isNew: false, photoUrl: img("photo-1509316785289-025f5b846b35") },
  { id: 4, slug: "fjord-kayak-tour", title: "Fjord kayak tour", location: "Bergen", priceLabel: "$95 person", isNew: false, photoUrl: img("photo-1544551763-46a013bb70d5") },
  { id: 5, slug: "night-market-food-crawl", title: "Night market food crawl", location: "Bangkok", priceLabel: "$42 person", isNew: true, photoUrl: img("photo-1504674900247-0877df9cc836") },
  { id: 6, slug: "alpine-via-ferrata-climb", title: "Alpine via ferrata climb", location: "Chamonix", priceLabel: "$110 person", isNew: false, photoUrl: img("photo-1522163182402-834f871fd851") },
  { id: 7, slug: "coastal-cliff-paragliding", title: "Coastal cliff paragliding", location: "Algarve", priceLabel: "$135 person", isNew: true, photoUrl: img("photo-1779223853236-0d70d26028f1") },
  { id: 8, slug: "vineyard-sunset-tasting", title: "Vineyard sunset tasting", location: "Tuscany", priceLabel: "$78 person", isNew: false, photoUrl: img("photo-1506377247377-2a5b3b417ebb") },
];

export const FALLBACK_JOURNAL: JournalPost[] = [
  { id: 1, slug: "best-time-to-visit-the-greek-islands", title: "Best time to visit the Greek islands", publishedOn: "Aug 12, 2026", excerpt: "Shoulder-season crowds are thinner and the light is better for photos.", photoUrl: img("photo-1519046904884-53103b34b206") },
  { id: 2, slug: "packing-light-for-a-two-week-trip", title: "Packing light for a two-week trip", publishedOn: "Jul 28, 2026", excerpt: "One carry-on, three outfits you can mix, and a packable rain shell.", photoUrl: img("photo-1553531384-cc64ac80f931") },
  { id: 3, slug: "inside-our-kyoto-small-group-trail", title: "Inside our Kyoto small-group trail", publishedOn: "Jul 9, 2026", excerpt: "Why we cap this trip at eight travelers and start before sunrise.", photoUrl: img("photo-1528164344705-47542687000d") },
];

export const DESTINATIONS = [
  { city: "Lisbon", detail: "42 tours", icon: "🚋" },
  { city: "Kyoto", detail: "31 tours", icon: "⛩️" },
  { city: "Cape Town", detail: "27 tours", icon: "⛰️" },
  { city: "Reykjavik", detail: "19 tours", icon: "🌋" },
  { city: "Bali", detail: "58 tours", icon: "🛕" },
  { city: "Marrakech", detail: "23 tours", icon: "🕌" },
];

export const CATEGORIES = [
  "Beach & coastal",
  "Mountain & trekking",
  "City breaks",
  "Cultural & heritage",
  "Wildlife & safari",
  "Luxury & wellness",
];

export const ABOUT_STATS = [
  { value: "2014", label: "Founded" },
  { value: "12,000+", label: "Travelers hosted" },
  { value: "46", label: "Countries covered" },
];

export const ABOUT_VALUES = [
  { title: "Local expertise", text: "Every guide lives where your trip happens." },
  { title: "Small groups", text: "Most trips are capped at ten travelers." },
  { title: "Fair pricing", text: "No commission-driven detours or hidden fees." },
];

export const CONTACT_DETAILS = [
  { label: "Address", value: "128 Harbor Street, Lisbon, Portugal" },
  { label: "Phone", value: "+351 21 555 0134" },
  { label: "Email", value: "hello@farhaven.example" },
  { label: "Hours", value: "Mon–Fri, 9:00–18:00 WET" },
];

export const FOOTER_COLUMNS = [
  { title: "Company", links: ["About us", "Journal", "Contact"] },
  { title: "Support", links: ["Help center", "Cancellation options", "Trust & safety"] },
  { title: "Legal", links: ["Privacy policy", "Terms of service", "Accessibility"] },
];

export const HELP_FAQS = [
  {
    question: "How do I book a trip?",
    answer:
      "Pick a tour or build a tailor-made itinerary, then reserve your spot with a deposit. We confirm availability and send a full payment schedule within one business day.",
  },
  {
    question: "Can I change my travel dates after booking?",
    answer:
      "Yes, most trips can be rescheduled once for free up to 30 days before departure. See Cancellation options for the exact windows on your trip.",
  },
  {
    question: "What's included in the price?",
    answer:
      "Accommodation, listed activities, local guides, and the transport described in the itinerary. Flights, travel insurance, and personal spending are not included unless stated.",
  },
  {
    question: "Do you offer group discounts?",
    answer:
      "Groups of six or more travelling together get a discount applied automatically at checkout. Contact us for private group departures.",
  },
  {
    question: "How do I reach a guide during my trip?",
    answer:
      "Every traveler gets a local emergency number and a shared itinerary with their guide's contact details before departure.",
  },
];

export const CANCELLATION_TIERS = [
  {
    window: "30+ days before departure",
    refund: "Full refund",
    detail: "Cancel for any reason and get 100% of what you've paid back.",
  },
  {
    window: "15–29 days before departure",
    refund: "50% refund",
    detail: "Half of the trip cost is refunded; the deposit covers guide and lodging holds already made.",
  },
  {
    window: "0–14 days before departure",
    refund: "No refund",
    detail: "Bookings this close to departure are non-refundable, but can usually be rescheduled instead.",
  },
];

export const TRUST_PILLARS = [
  {
    title: "Vetted local guides",
    text: "Every guide is interviewed, background-checked, and re-certified each year.",
  },
  {
    title: "Secure payments",
    text: "Payments are processed by PCI-compliant providers, and we never store card details.",
  },
  {
    title: "24/7 traveler support",
    text: "A real person is reachable by phone or chat at any hour during an active trip.",
  },
  {
    title: "Transparent reviews",
    text: "Ratings come only from travelers who completed a booked trip with us.",
  },
];

export const SITE_MAP = [
  {
    title: "Explore",
    links: [
      { label: "Home", href: "/" },
      { label: "Destinations", href: "/destinations" },
      { label: "Journal", href: "/journal" },
    ],
  },
  {
    title: "Company",
    links: [
      { label: "About us", href: "/about" },
      { label: "Contact", href: "/contact" },
    ],
  },
  {
    title: "Support",
    links: [
      { label: "Help center", href: "/help" },
      { label: "Cancellation options", href: "/cancellations" },
      { label: "Trust & safety", href: "/trust-safety" },
    ],
  },
  {
    title: "Legal",
    links: [
      { label: "Privacy policy", href: "/privacy" },
      { label: "Terms of service", href: "/terms" },
      { label: "Accessibility", href: "/accessibility" },
    ],
  },
  {
    title: "Account",
    links: [
      { label: "Log in", href: "/login" },
      { label: "Register", href: "/register" },
      { label: "Profile", href: "/profile" },
    ],
  },
];
