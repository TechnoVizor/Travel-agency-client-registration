"use client";

import { useCallback, useEffect, useState } from "react";
import type { Client } from "./types";

const TOKEN_KEY = "farhaven.token";
const CLIENT_KEY = "farhaven.client";

export function saveSession(token: string, client: Client) {
  try {
    localStorage.setItem(TOKEN_KEY, token);
    localStorage.setItem(CLIENT_KEY, JSON.stringify(client));
  } catch {
    /* storage unavailable — non-fatal */
  }
}

export function clearSession() {
  try {
    localStorage.removeItem(TOKEN_KEY);
    localStorage.removeItem(CLIENT_KEY);
  } catch {
    /* ignore */
  }
}

export function readSession(): { token: string; client: Client } | null {
  try {
    const token = localStorage.getItem(TOKEN_KEY);
    const raw = localStorage.getItem(CLIENT_KEY);
    if (!token || !raw) return null;
    return { token, client: JSON.parse(raw) as Client };
  } catch {
    return null;
  }
}

/** Small hook for header/account UI. */
export function useSession() {
  const [client, setClient] = useState<Client | null>(null);

  useEffect(() => {
    setClient(readSession()?.client ?? null);
    const sync = () => setClient(readSession()?.client ?? null);
    window.addEventListener("storage", sync);
    return () => window.removeEventListener("storage", sync);
  }, []);

  const signOut = useCallback(() => {
    clearSession();
    setClient(null);
  }, []);

  return { client, signOut };
}
