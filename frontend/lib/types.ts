export type Tour = {
  id: number;
  slug: string;
  title: string;
  country: string;
  durationDays: number;
  groupType: string;
  priceCents: number;
  rating: number;
  photoUrl: string;
  featured: boolean;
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
  publishedOn: string;
  excerpt: string;
  photoUrl: string;
};

export type Preference = { id: number; clientId: number; key: string };

export type Client = {
  id: number;
  fullName: string;
  email: string;
  travelers: number;
  emailVerified: boolean;
  preferences?: Preference[];
  createdAt: string;
  updatedAt: string;
};

export type AuthResponse = { token: string; client: Client };

export type PreferenceOption = { id: string; label: string };

export const PREFERENCE_OPTIONS: PreferenceOption[] = [
  { id: "beach", label: "Beach & coastal" },
  { id: "mountain", label: "Mountain & trekking" },
  { id: "city", label: "City breaks" },
  { id: "culture", label: "Cultural & heritage" },
  { id: "safari", label: "Wildlife & safari" },
  { id: "wellness", label: "Luxury & wellness" },
];
