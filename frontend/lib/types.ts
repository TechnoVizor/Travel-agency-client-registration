export type Tour = {
  id: number;
  slug: string;
  title: string;
  /** Our own editorial pick (also used to resolve the Viator destination
   * server-side) - the real Viator title rarely leads with the city name,
   * so this is the one to use for city-scoped lookups (Wikipedia, hotels). */
  city: string;
  country: string;
  durationDays: number;
  groupType: string;
  category: string;
  /** Minor units of `currency`. USD unless the request carried ?currency=. */
  priceCents: number;
  /** ISO 4217 the API converted priceCents into; absent means USD (#13). */
  currency?: string;
  rating: number;
  /** Real Viator review count backing `rating` - there's no local review
   * pool for a synced tour, see TourDetail's dropped review-composer note. */
  reviewCount: number;
  photoUrl: string;
  featured: boolean;
  /** The real Viator product page. Shown as a secondary "View on Viator"
   * link - Reserve still books through Farhaven's own flow. */
  bookingUrl?: string;
};

export type ItineraryStop = { title: string; text: string };
export type Faq = { q: string; a: string };
export type DestinationCity = { city: string; detail: string; icon: string };

// The full tour payload from GET /tours/:slug — the lean Tour fields plus
// the localised long-form content merged in by the API. meetingPoint,
// whatToBring and faqs come back absent/empty for a Viator-synced tour
// (Viator has no clean data for any of them) - callers must check before
// rendering those sections rather than assume they're populated.
export type TourDetail = Tour & {
  gallery: string[];
  lat?: number;
  lng?: number;
  summary: string;
  highlights: string[];
  included: string[];
  excluded: string[];
  itinerary: ItineraryStop[];
  meetingPoint?: { address: string; directions: string; transit: string };
  whatToBring: string[];
  faqs: Faq[];
};

export type Experience = {
  id: number;
  slug: string;
  title: string;
  location: string;
  priceLabel: string;
  isNew: boolean;
  photoUrl: string;
};

export type JournalPost = {
  id: number;
  slug: string;
  title: string;
  publishedAt: string;
  excerpt: string;
  body?: string;
  photoUrl: string;
};

export type Preference = { id: number; clientId: number; key: string };

export type Client = {
  id: number;
  fullName: string;
  email: string;
  travelers: number;
  avatarUrl: string;
  // True once the account signs in with Google (its password is disabled).
  // Absent on sessions saved before this field existed, treated as false.
  googleLinked?: boolean;
  preferences?: Preference[];
  createdAt: string;
  updatedAt: string;
};

export type AuthResponse = { token: string; client: Client };

export type WishlistItem = {
  id: number;
  clientId: number;
  tourId: number;
  tour: Tour;
  createdAt: string;
};

export type TripHistoryEntry = {
  id: number;
  clientId: number;
  tourId: number;
  tour: Tour;
  visitedOn: string;
  createdAt: string;
};

export type Booking = {
  id: number;
  clientId: number;
  tourId: number;
  tour: Tour;
  travelers: number;
  /** ISO yyyy-mm-dd */
  startDate: string;
  status: "pending" | "confirmed" | "cancelled";
  /** Total for the party (tour.priceCents * travelers). Minor units of `currency`. */
  priceCents: number;
  currency?: string;
  createdAt: string;
};

export type CitySummary = {
  title: string;
  description?: string;
  extract: string;
  thumbnailUrl?: string;
  wikipediaUrl?: string;
};

export type Hotel = {
  hotelId: string;
  name: string;
  address?: string;
  lat?: number;
  lng?: number;
  starRating?: number;
  rating?: number;
  reviewCount?: number;
  photoUrl?: string;
  /** The hotel's own site, when Geoapify has one - preferred over a
   * Booking.com name search as the redirect target (see HotelCard). */
  website?: string;
  provider: string;
};

export type CityHotels = { hotels: Hotel[]; searchUrl?: string };

export type PreferenceOption = { id: string; label: string };

export const PREFERENCE_OPTIONS: PreferenceOption[] = [
  { id: "beach", label: "Beach & coastal" },
  { id: "mountain", label: "Mountain & trekking" },
  { id: "city", label: "City breaks" },
  { id: "culture", label: "Cultural & heritage" },
  { id: "safari", label: "Wildlife & safari" },
  { id: "wellness", label: "Luxury & wellness" },
];
