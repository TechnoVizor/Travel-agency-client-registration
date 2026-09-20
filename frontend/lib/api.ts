import type {
  AuthResponse,
  Booking,
  TripHistoryEntry,
  WishlistItem,
} from "./types";
import { readCurrencyCookie } from "./currency";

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

// The catalogue endpoints get ?currency= from a Server Component re-reading
// the cookie on every request (see lib/catalog.ts) - but the client-only
// /me/* endpoints below (bookings, wishlist, trip history) are fetched
// straight from the browser, so they have to attach the current choice
// themselves. useCurrency() (lib/currency.ts) is what makes the calling
// component re-fetch when it changes.
function withCurrency(path: string): string {
  const code = readCurrencyCookie();
  if (!code || code === "USD") return path;
  const sep = path.includes("?") ? "&" : "?";
  return `${path}${sep}currency=${encodeURIComponent(code)}`;
}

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
    turnstileToken?: string;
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

  /** `code` is the one-time authorization code Google's popup hands to the
   *  browser; the backend redeems it for the user's identity. */
  google: (payload: { code: string }) =>
    api<AuthResponse>("/auth/google", {
      method: "POST",
      body: JSON.stringify(payload),
    }),
};

export const inquiriesApi = {
  create: (payload: { name: string; email: string; message: string; website?: string; turnstileToken?: string }) =>
    api("/inquiries", { method: "POST", body: JSON.stringify(payload) }),
};

export const newsletterApi = {
  subscribe: (payload: { email: string; website?: string; turnstileToken?: string }) =>
    api("/newsletter", { method: "POST", body: JSON.stringify(payload) }),
};

export const meApi = {
  // Changing the password bumps the account's token_version server-side,
  // invalidating every previously issued token including the one this
  // request is authenticated with - the response carries a freshly issued
  // one so the caller isn't logged out by the change it just made.
  changePassword: (token: string, payload: { currentPassword: string; newPassword: string }) =>
    api<{ status: string; token: string }>("/me/password", {
      method: "PUT",
      token,
      body: JSON.stringify(payload),
    }),

  /** Invalidates every token issued for this account, this one included. */
  logoutAll: (token: string) =>
    api<{ status: string }>("/me/logout-all", { method: "POST", token }),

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
    list: (token: string) => api<WishlistItem[]>(withCurrency("/me/wishlist"), { token }),
    add: (token: string, tourId: number) =>
      api(`/me/wishlist/${tourId}`, { method: "POST", token }),
    remove: (token: string, tourId: number) =>
      api(`/me/wishlist/${tourId}`, { method: "DELETE", token }),
  },

  trips: {
    list: (token: string) => api<TripHistoryEntry[]>(withCurrency("/me/trips"), { token }),
  },

  bookings: {
    list: (token: string) => api<Booking[]>(withCurrency("/me/bookings"), { token }),
    create: (
      token: string,
      payload: { tourId: number; travelers: number; startDate: string },
    ) =>
      api<Booking>(withCurrency("/me/bookings"), {
        method: "POST",
        token,
        body: JSON.stringify(payload),
      }),
    cancel: (token: string, id: number) =>
      api<Booking>(withCurrency(`/me/bookings/${id}/cancel`), { method: "POST", token }),
  },
};
