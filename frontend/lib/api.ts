import type {
  AuthResponse,
  Booking,
  Review,
  TripHistoryEntry,
  WishlistItem,
} from "./types";

// Browser-facing base (also used for <Image> host derivation in next.config).
export const API_URL =
  process.env.NEXT_PUBLIC_API_URL?.replace(/\/$/, "") ?? "http://localhost:8080";

// On the server the browser base (localhost:8080) isn't reachable from
// inside the container, so server-side fetches use the compose service
// name. Set API_INTERNAL_URL in deploys; falls back to API_URL elsewhere.
export const API_BASE =
  typeof window === "undefined"
    ? (process.env.API_INTERNAL_URL?.replace(/\/$/, "") ?? API_URL)
    : API_URL;

export class ApiError extends Error {
  status: number;
  constructor(status: number, message: string) {
    super(message);
    this.status = status;
  }
}

type ApiOptions = RequestInit & { token?: string };

/** Thin fetch wrapper around the Go REST API. Usable from server or client. */
export async function api<T>(path: string, options: ApiOptions = {}): Promise<T> {
  const { token, headers, ...rest } = options;
  const res = await fetch(`${API_BASE}/api/v1${path}`, {
    ...rest,
    headers: {
      "Content-Type": "application/json",
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
      ...headers,
    },
  });

  const text = await res.text();
  const body = text ? JSON.parse(text) : null;

  if (!res.ok) {
    const message =
      (body && typeof body === "object" && "error" in body && body.error) ||
      `Request failed (${res.status})`;
    throw new ApiError(res.status, message as string);
  }
  return body as T;
}

export const authApi = {
  register: (payload: {
    fullName: string;
    email: string;
    password: string;
    travelers: number;
    preferences: string[];
  }) =>
    api<AuthResponse>("/auth/register", {
      method: "POST",
      body: JSON.stringify(payload),
    }),

  login: (payload: { email: string; password: string }) =>
    api<AuthResponse>("/auth/login", {
      method: "POST",
      body: JSON.stringify(payload),
    }),
};

export const inquiriesApi = {
  create: (payload: { name: string; email: string; message: string; website?: string }) =>
    api("/inquiries", { method: "POST", body: JSON.stringify(payload) }),
};

export const reviewsApi = {
  create: (token: string, slug: string, payload: { rating: number; text: string }) =>
    api<Review>(`/tours/${slug}/reviews`, {
      method: "POST",
      token,
      body: JSON.stringify(payload),
    }),
};

export const translateApi = {
  translate: (payload: { text: string; source: string; target: string }) =>
    api<{ text: string; source: string; target: string; provider: string }>(
      "/translate",
      { method: "POST", body: JSON.stringify(payload) },
    ),
};

export const meApi = {
  changePassword: (token: string, payload: { currentPassword: string; newPassword: string }) =>
    api<{ status: string }>("/me/password", {
      method: "PUT",
      token,
      body: JSON.stringify(payload),
    }),

  resetAvatar: (token: string) =>
    api<{ avatarUrl: string }>("/me/avatar", { method: "DELETE", token }),

  /** Multipart upload, so it bypasses api()'s JSON Content-Type entirely. */
  async uploadAvatar(token: string, file: File): Promise<{ avatarUrl: string }> {
    const form = new FormData();
    form.append("avatar", file);
    const res = await fetch(`${API_URL}/api/v1/me/avatar`, {
      method: "POST",
      headers: { Authorization: `Bearer ${token}` },
      body: form,
    });
    const body = await res.json();
    if (!res.ok) throw new ApiError(res.status, body?.error ?? "Could not upload avatar");
    return body;
  },

  wishlist: {
    list: (token: string) => api<WishlistItem[]>("/me/wishlist", { token }),
    add: (token: string, tourId: number) =>
      api(`/me/wishlist/${tourId}`, { method: "POST", token }),
    remove: (token: string, tourId: number) =>
      api(`/me/wishlist/${tourId}`, { method: "DELETE", token }),
  },

  trips: {
    list: (token: string) => api<TripHistoryEntry[]>("/me/trips", { token }),
  },

  bookings: {
    list: (token: string) => api<Booking[]>("/me/bookings", { token }),
    create: (
      token: string,
      payload: { tourId: number; travelers: number; startDate: string },
    ) =>
      api<Booking>("/me/bookings", {
        method: "POST",
        token,
        body: JSON.stringify(payload),
      }),
    cancel: (token: string, id: number) =>
      api<Booking>(`/me/bookings/${id}/cancel`, { method: "POST", token }),
  },
};
