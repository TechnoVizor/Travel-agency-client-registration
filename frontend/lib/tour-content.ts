import type { Tour } from "./types";

/**
 * Front-end-only supplementary content for the tour detail page. The API's
 * Tour record is intentionally thin (no coordinates, itinerary, inclusions
 * or reviews), so the richer sections a booking page needs (a location
 * map, "what's included", a day-by-day, verified reviews) are sourced
 * here. Three marquee tours get hand-written copy; the rest fall back to a
 * generic builder keyed off the tour's own fields.
 */

export type ItineraryStop = { title: string; text: string };
export type Faq = { q: string; a: string };
export type Review = {
  name: string;
  country: string;
  date: string;
  rating: number;
  text: string;
};

export type TourContent = {
  summary: string;
  highlights: string[];
  included: string[];
  excluded: string[];
  itinerary: ItineraryStop[];
  meetingPoint: { address: string; directions: string; transit: string };
  whatToBring: string[];
  faqs: Faq[];
  /** Photo URLs of the place. 5 for the marquee tours (served from
   *  /public/tours, since a burst of remote Unsplash requests is
   *  unreliable against the dockerised dev server); the generic builder
   *  returns just the tour's own photo. */
  gallery: string[];
};

// City-centre coordinates matching each seed tour, for the location map.
export const TOUR_COORDS: Record<string, [number, number]> = {
  "bali-beach-retreat": [-8.6705, 115.2126],
  "kyoto-temple-trail": [35.0116, 135.7681],
  "swiss-alps-trek": [46.0207, 7.7491],
  "marrakech-medina": [31.6295, -7.9811],
  "santorini-caldera": [36.4162, 25.429],
  "lisbon-coastal-drive": [38.7223, -9.1393],
  "prague-old-town-walk": [50.0875, 14.4213],
  "cape-town-safari": [-33.9249, 18.4241],
  "new-york-city-lights": [40.758, -73.9855],
  "sydney-harbour-cruise": [-33.861, 151.21],
};

export function tourCoords(slug: string): [number, number] {
  return TOUR_COORDS[slug] ?? [38.7223, -9.1393];
}

export function mapsLink([lat, lng]: [number, number], label: string): string {
  return `https://www.google.com/maps/search/?api=1&query=${lat},${lng}&query_place_id=${encodeURIComponent(
    label,
  )}`;
}

// ---------------------------------------------------------------------------
// Reviews
// ---------------------------------------------------------------------------

// A shared pool of plausible traveler reviews. Each tour draws a rotated
// slice keyed off its id, so counts and voices differ per page without a
// per-tour reviews table.
const REVIEW_POOL: Review[] = [
  {
    name: "Marta Nowak",
    country: "Poland",
    date: "Aug 2026",
    rating: 5,
    text: "Exactly the trip the page promised. Small group, a guide who actually lives there, and not one moment that felt like a sales stop. Would book again without thinking.",
  },
  {
    name: "James Whitfield",
    country: "United Kingdom",
    date: "Aug 2026",
    rating: 5,
    text: "The pacing was the standout. Enough structure that we never felt lost, enough free time that it never felt like a school trip. Our guide adjusted the route twice based on weather and it worked out better than the plan.",
  },
  {
    name: "Sofia Duarte",
    country: "Portugal",
    date: "Jul 2026",
    rating: 4,
    text: "Genuinely great few days. Docked a star only because one transfer ran late and we lost an afternoon. Everything else was well organised and the group stayed a comfortable size.",
  },
  {
    name: "Kenji Aoki",
    country: "Japan",
    date: "Jul 2026",
    rating: 5,
    text: "Booked for my parents and joined last minute. The guide was patient with three generations walking at very different speeds. Clear instructions ahead of time, easy meeting point, no surprises on cost.",
  },
  {
    name: "Rachel Adeyemi",
    country: "United States",
    date: "Jul 2026",
    rating: 5,
    text: "I research everything to death before booking and this still beat expectations. The included meals were local spots, not tourist canteens, and the reserve-now-pay-later option made it painless to commit early.",
  },
  {
    name: "Liam O'Connor",
    country: "Ireland",
    date: "Jun 2026",
    rating: 4,
    text: "Solid, honest trip. The itinerary is accurate, and what's listed is what you get. Bring proper shoes, there is more walking than the summary lets on.",
  },
  {
    name: "Nadia Haddad",
    country: "France",
    date: "Jun 2026",
    rating: 5,
    text: "Third time booking with Farhaven and the reason is consistency. Same standard of guide, same no-nonsense logistics, same fair price. The map and directions in the confirmation email were spot on.",
  },
  {
    name: "Thomas Berg",
    country: "Germany",
    date: "May 2026",
    rating: 5,
    text: "Reserved a spot nine months out and every update arrived when they said it would. Day-of, the guide met us early to sort tickets so the group didn't queue. Small thing, big difference.",
  },
  {
    name: "Priya Menon",
    country: "India",
    date: "May 2026",
    rating: 4,
    text: "Beautiful route and a knowledgeable guide. One morning felt a little rushed to fit everything in, and I'd have traded a stop for more time at the main site. Still very much worth it.",
  },
  {
    name: "Elena Rossi",
    country: "Italy",
    date: "Apr 2026",
    rating: 5,
    text: "No hidden detours, no gift-shop stops, no upsell. Just the trip. That is rarer than it should be. The cancellation terms were clear and I never needed them, which is the point.",
  },
];

const DIST_WEIGHTS: [number, number, number, number, number][] = [
  [0.9, 0.075, 0.015, 0.007, 0.003], // avg >= 4.9
  [0.83, 0.12, 0.03, 0.014, 0.006], // avg >= 4.8
  [0.75, 0.17, 0.05, 0.02, 0.01], // avg >= 4.7
  [0.66, 0.2, 0.08, 0.035, 0.025], // below
];

export type ReviewStats = {
  average: number;
  total: number;
  distribution: { stars: number; count: number }[];
  cards: Review[];
};

export function reviewStats(tour: Tour): ReviewStats {
  const total = 40 + ((tour.id * 37) % 160);
  const weights =
    tour.rating >= 4.9
      ? DIST_WEIGHTS[0]
      : tour.rating >= 4.8
        ? DIST_WEIGHTS[1]
        : tour.rating >= 4.7
          ? DIST_WEIGHTS[2]
          : DIST_WEIGHTS[3];

  const counts = weights.map((w) => Math.round(w * total));
  // Push any rounding drift into the 5-star bucket so the columns sum to total.
  counts[0] += total - counts.reduce((a, b) => a + b, 0);
  const distribution = counts.map((count, i) => ({ stars: 5 - i, count }));

  const offset = tour.id % REVIEW_POOL.length;
  const cards = [...REVIEW_POOL.slice(offset), ...REVIEW_POOL.slice(0, offset)];

  return { average: tour.rating, total, distribution, cards };
}

// ---------------------------------------------------------------------------
// Section content
// ---------------------------------------------------------------------------

function genericContent(tour: Tour): TourContent {
  const { country, durationDays, groupType, title } = tour;
  const selfGuided = /self/i.test(groupType);

  const itinerary: ItineraryStop[] = Array.from(
    { length: durationDays },
    (_, i) => {
      if (i === 0)
        return {
          title: "Arrival and welcome",
          text: `Meet your guide in ${country}, settle in, and walk through the plan for the days ahead over a first meal together.`,
        };
      if (i === durationDays - 1)
        return {
          title: "Free morning and departure",
          text: "A relaxed final morning for last photos or a coffee before transfers. No fixed activities so you can catch any onward travel.",
        };
      return {
        title: `Day ${i + 1}`,
        text: `A full day on the route: the main sights at an unhurried pace, a local lunch stop, and unscheduled time in the afternoon to explore on your own.`,
      };
    },
  );

  return {
    summary: `${title} is a ${durationDays}-day ${groupType.toLowerCase()} trip through ${country}. The route is one our team has travelled themselves: local guides, honest logistics, and time built in to slow down rather than a checklist of stops.`,
    highlights: [
      `${durationDays} days across ${country} at a human pace`,
      groupType.includes("Private")
        ? "A private guide for just your party"
        : "A capped small group, never a coach load",
      "Local guides who live where the trip happens",
      "No commission-driven shopping stops or hidden detours",
    ],
    included: [
      "Local guide for all scheduled activities",
      selfGuided ? "Detailed route notes and offline maps" : "Ground transport described in the itinerary",
      "Entry tickets to listed sights",
      "Selected meals as noted in the day-by-day",
    ],
    excluded: [
      "International flights",
      "Travel insurance",
      "Personal spending and tips",
      "Meals not listed in the itinerary",
    ],
    itinerary,
    meetingPoint: {
      address: `${country}. The exact meeting point is confirmed in your booking email`,
      directions:
        "Your confirmation includes a pinned map, the guide's phone number, and a nearby landmark to aim for. Aim to arrive ten minutes early.",
      transit:
        "Public transport gets you within a short walk. If you're driving, paid parking is usually available nearby, so ask us and we'll send options.",
    },
    whatToBring: [
      "Comfortable walking shoes",
      "Weather-appropriate layers",
      "Reusable water bottle",
      "Passport or photo ID",
    ],
    faqs: [
      {
        q: "How large is the group?",
        a: groupType.includes("Private")
          ? "This departure is private: just you and the people you book with, plus your guide."
          : "Small-group departures are capped so everyone can hear the guide and move at one pace. Most run with six to ten travellers.",
      },
      {
        q: "What's the fitness level?",
        a: "Moderate. Expect a few hours of walking on most days, some of it on uneven ground. Nothing technical, but a reasonable level of comfort on your feet helps.",
      },
      {
        q: "Can I book now and pay later?",
        a: "Yes. Reserve your spot with a deposit and we'll send a payment schedule. The balance is due closer to departure.",
      },
      {
        q: "What happens if the weather turns?",
        a: "Guides carry a wet-weather version of each day and will reorder the route to make the most of conditions. Trips run rain or shine.",
      },
    ],
    gallery: [tour.photoUrl],
  };
}

const RICH: Record<string, TourContent> = {
  "new-york-city-lights": {
    summary:
      "Five self-guided days built around New York after dark. You get a tuned route, timed tips for the views that are worth the queue, and a local on call, then you walk it at your own speed. Made for travellers who want the city without a flag to follow.",
    highlights: [
      "Rooftop and skyline viewpoints timed for golden hour and blue hour",
      "A walkable evening route through Midtown, the Village and DUMBO",
      "Skip-the-line entry to one observation deck of your choice",
      "A local guide reachable by phone the whole trip",
    ],
    included: [
      "Curated 5-day route with offline maps",
      "One observation deck ticket (Edge, Top of the Rock or Empire State)",
      "A subway card loaded for the week",
      "24/7 phone support from a New York-based guide",
    ],
    excluded: [
      "Flights and airport transfers",
      "Accommodation",
      "Meals and drinks",
      "Broadway or event tickets",
    ],
    itinerary: [
      {
        title: "Midtown by night",
        text: "Start at Bryant Park, work up through the Theater District, and finish on an observation deck for the first skyline view. Notes tell you which entrance and which time slot to book.",
      },
      {
        title: "Downtown and the bridges",
        text: "The Financial District after the crowds leave, then a walk across Brooklyn Bridge into DUMBO for the Manhattan Bridge shot everyone wants and few frame well.",
      },
      {
        title: "The Village and the High Line",
        text: "Greenwich Village at dusk, the High Line lit up, and a stretch of Chelsea galleries that stay open late on Thursdays.",
      },
      {
        title: "Uptown and the park",
        text: "Central Park's quieter northern half, the reservoir at sunset, and the Upper East Side museum mile if you want an indoor afternoon.",
      },
      {
        title: "Your New York",
        text: "A short list of neighbourhood options (Harlem, Williamsburg, Long Island City) to pick from, then an easy route back for onward travel.",
      },
    ],
    meetingPoint: {
      address: "Bryant Park, 42nd St entrance, New York, NY 10018",
      directions:
        "No fixed meeting. The trip is self-guided from day one. The welcome call happens the evening before by phone, and the route notes start at the Bryant Park fountain.",
      transit:
        "B, D, F or M to 42 St–Bryant Pk, or the 7 to 5 Av. From JFK take the AirTrain to the E train; from Newark take the train to Penn Station and walk five minutes.",
    },
    whatToBring: [
      "Shoes you can walk 15,000 steps in",
      "A light layer for the evenings",
      "A phone power bank",
      "A camera if you shoot more than a phone allows",
    ],
    faqs: [
      {
        q: "Is this actually guided?",
        a: "It's self-guided. You get the route, the timings and a local on the phone, but you walk it alone or with your own party. There is no group and no daily meet-up.",
      },
      {
        q: "Which observation deck should I pick?",
        a: "Edge for the open-air glass floor, Top of the Rock for the Empire State in your photo, Empire State for the classic. The notes cover the best slot for each.",
      },
      {
        q: "Do I need to book anything myself?",
        a: "Only your flights and hotel. The deck ticket, subway card and route are handled. Restaurant and bar suggestions are in the notes but not reserved.",
      },
      {
        q: "Is it safe to walk the route at night?",
        a: "The route sticks to busy, well-lit areas and ends each evening by a reasonable hour. Your guide flags anything to skip if you're travelling solo.",
      },
    ],
    gallery: [
      "/tours/nyc-1.jpg",
      "/tours/nyc-2.jpg",
      "/tours/nyc-3.jpg",
      "/tours/nyc-4.jpg",
      "/tours/nyc-5.jpg",
    ],
  },
  "kyoto-temple-trail": {
    summary:
      "Six days walking Kyoto's temple districts with a private guide who starts before the gates open. Early light, quiet gravel, and the context that turns a photo stop into something you remember. Paced for people who would rather see four places properly than ten in passing.",
    highlights: [
      "Fushimi Inari's gates before the day-trippers arrive",
      "A private guide, licensed and Kyoto-born, for all six days",
      "A tea ceremony in a working machiya, not a display room",
      "The Philosopher's Path and northern Higashiyama on foot",
    ],
    included: [
      "Private licensed guide for six full days",
      "All temple and shrine entry fees",
      "A private tea ceremony",
      "Daily rail and bus passes for the group",
    ],
    excluded: [
      "Flights and airport transfers",
      "Accommodation",
      "Most lunches and all dinners",
      "Personal spending",
    ],
    itinerary: [
      {
        title: "Southern Higashiyama",
        text: "Kiyomizu-dera at opening, then down through Sannenzaka and Ninenzaka before the lanes fill, finishing at Yasaka Shrine.",
      },
      {
        title: "Fushimi Inari at dawn",
        text: "On the mountain for first light, up through the gates to the quiet upper shrines, and back down as the first tour groups start up.",
      },
      {
        title: "Arashiyama and the west",
        text: "The bamboo grove early, Tenryu-ji's garden, and a slow afternoon along the river to the lesser-visited Gio-ji moss temple.",
      },
      {
        title: "The northern temples",
        text: "Kinkaku-ji's gold pavilion, Ryoan-ji's rock garden, and Ninna-ji, with the timing worked so you beat the coaches at each.",
      },
      {
        title: "The Philosopher's Path",
        text: "Ginkaku-ji, then the canal path south past Honen-in and Eikan-do, ending at Nanzen-ji's aqueduct and a tea ceremony nearby.",
      },
      {
        title: "Free day with options",
        text: "Nothing scheduled. Your guide leaves a shortlist (Daitoku-ji's sub-temples, a day trip to Nara, or Nishiki Market) and is reachable if plans change.",
      },
    ],
    meetingPoint: {
      address: "Kyoto Station, Central Gate (中央口), under the big clock",
      directions:
        "Meet your guide at the Central Gate inside Kyoto Station each morning, or arrange a pickup from your hotel lobby the evening before. The guide carries a small Farhaven card.",
      transit:
        "Kyoto Station is the terminus for the Haruka express from Kansai Airport (about 75 minutes) and every city bus line. Most Higashiyama hotels are a 10-minute taxi from the station.",
    },
    whatToBring: [
      "Slip-on shoes, since you'll remove them at temples",
      "Socks without holes, for the same reason",
      "A small cash amount for lunches and offerings",
      "A light rain layer in the June–July season",
    ],
    faqs: [
      {
        q: "How early are the early starts?",
        a: "Two mornings begin around 6:00 to reach Fushimi Inari and the bamboo grove before the crowds. The rest start at a civil 8:30 to 9:00.",
      },
      {
        q: "Is six days of temples too many?",
        a: "The route is built to vary across gardens, mountain shrines, a market and a tea ceremony, so it doesn't blur. The free day also breaks it up.",
      },
      {
        q: "Can the guide handle dietary needs?",
        a: "Yes. Tell us before departure and the guide will steer lunch recommendations accordingly. Kyoto has good vegetarian and Buddhist cuisine options.",
      },
      {
        q: "What if it rains?",
        a: "Kyoto in the rain is quieter and the moss is at its best. The guide shifts the order to favour covered walks and interiors, and carries spare umbrellas.",
      },
    ],
    gallery: [
      "/tours/kyoto-1.jpg",
      "/tours/kyoto-2.jpg",
      "/tours/kyoto-3.jpg",
      "/tours/kyoto-4.jpg",
      "/tours/kyoto-5.jpg",
    ],
  },
  "bali-beach-retreat": {
    summary:
      "Seven days on Bali's south and east coasts in a small group, built around water and rest rather than a packed sightseeing list. Mornings in the sea, afternoons unscheduled, and a couple of set-piece days for the temples and rice terraces that earn the trip inland.",
    highlights: [
      "A capped small group, most departures run with eight",
      "Sunrise snorkel off Amed with a local boat captain",
      "A day at the Tegallalang rice terraces and Tirta Empul",
      "Long stretches of genuinely free beach time",
    ],
    included: [
      "Small-group guide for seven days",
      "Airport transfers on the standard arrival day",
      "Snorkel gear and the Amed boat trip",
      "Daily breakfast and two group dinners",
    ],
    excluded: [
      "International flights",
      "Accommodation",
      "Lunches and most dinners",
      "Spa treatments and personal spending",
    ],
    itinerary: [
      {
        title: "Arrival in the south",
        text: "Airport pickup, a transfer to the Bukit peninsula, and a first sunset at Uluwatu with a welcome dinner above the cliffs.",
      },
      {
        title: "Bukit beaches",
        text: "A slow day between the peninsula's coves (Padang Padang, Bingin, Nyang Nyang if the tide allows), with the afternoon left open.",
      },
      {
        title: "East to Amed",
        text: "The coast road east, a stop at the water palace in Tirtagangga, and into the fishing village of Amed by late afternoon.",
      },
      {
        title: "Amed by boat",
        text: "Out at sunrise with a local captain to snorkel the Japanese wreck and the coral gardens, back for a long lazy afternoon.",
      },
      {
        title: "Temples and terraces",
        text: "One inland day: the Tegallalang rice terraces early, a purification spring at Tirta Empul, and a late lunch in Ubud before returning to the coast.",
      },
      {
        title: "Free day",
        text: "Nothing planned. Dive course, a spa afternoon, or simply the beach, and the guide helps you book whatever you choose.",
      },
      {
        title: "Slow morning and departure",
        text: "A final swim, then transfers timed to your flight. Late checkout is arranged where the hotel allows.",
      },
    ],
    meetingPoint: {
      address: "Ngurah Rai International Airport (DPS), Domestic & International Arrivals",
      directions:
        "A Farhaven driver meets your flight in the arrivals hall with a name board. If your flight changes, message the trip number and we'll adjust the pickup.",
      transit:
        "The trip starts with an airport pickup, so no transit is needed on day one. For the free day, the guide arranges scooters or a driver as you prefer.",
    },
    whatToBring: [
      "Reef-safe sunscreen",
      "A rash guard for long snorkel sessions",
      "Sandals plus one pair of closed shoes for temples",
      "A sarong, or buy one on arrival for temple entry",
    ],
    faqs: [
      {
        q: "Is this a party trip?",
        a: "No. It's built around water, rest and a couple of culture days. Evenings are relaxed group dinners, not a bar crawl.",
      },
      {
        q: "Do I need to be a strong swimmer?",
        a: "For the snorkel day, basic confidence in open water is enough. The captain stays close and floatation is provided. Beach days are up to you.",
      },
      {
        q: "Why isn't accommodation included?",
        a: "Travellers wanted the freedom to pick their own level, from guesthouse to resort. We send a vetted shortlist near each night's location once you book.",
      },
      {
        q: "When is the best time to go?",
        a: "The dry season, April to October, has the calmest water for snorkelling. Departures run year-round; the guide works around afternoon rain in the wet months.",
      },
    ],
    gallery: [
      "/tours/bali-1.jpg",
      "/tours/bali-2.jpg",
      "/tours/bali-3.jpg",
      "/tours/bali-4.jpg",
      "/tours/bali-5.jpg",
    ],
  },
};

export function getTourContent(tour: Tour): TourContent {
  return RICH[tour.slug] ?? genericContent(tour);
}
