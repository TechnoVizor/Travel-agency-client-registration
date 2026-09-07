export type Tour = {
  id: number;
  slug: string;
  title: string;
  country: string;
  durationDays: number;
  groupType: string;
  category: string;
  priceCents: number;
  rating: number;
  photoUrl: string;
  featured: boolean;
};

export type ItineraryStop = { title: string; text: string };
export type Faq = { q: string; a: string };
export type DestinationCity = { city: string; detail: string; icon: string };

// The full tour payload from GET /tours/:slug — the lean Tour fields plus
// the localised long-form content merged in by the API.
export type TourDetail = Tour & {
  gallery: string[];
  lat?: number;
  lng?: number;
  summary: string;
  highlights: string[];
  included: string[];
  excluded: string[];
  itinerary: ItineraryStop[];
  meetingPoint: { address: string; directions: string; transit: string };
  whatToBring: string[];
  faqs: Faq[];
};

export type Review = {
  id: number;
  tourId: number;
  clientId?: number | null;
  authorName: string;
  country: string;
  rating: number;
  date: string;
  text: string;
  /** ISO 639-1 code detected from `text`; "" / absent when inconclusive. */
  lang?: string;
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
  emailVerified: boolean;
  avatarUrl: string;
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
