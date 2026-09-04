import type { AuthResponse } from "./types";

export const API_URL =
  process.env.NEXT_PUBLIC_API_URL?.replace(/\/$/, "") ?? "http://localhost:8080";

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
  const res = await fetch(`${API_URL}/api/v1${path}`, {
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
  create: (payload: { name: string; email: string; message: string }) =>
    api("/inquiries", { method: "POST", body: JSON.stringify(payload) }),
};
