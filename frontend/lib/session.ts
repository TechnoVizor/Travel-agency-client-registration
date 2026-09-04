"use client";

import { useCallback, useEffect, useState } from "react";
import type { Client } from "./types";

const TOKEN_KEY = "farhaven.token";
const CLIENT_KEY = "farhaven.client";
// The native "storage" event only fires in OTHER tabs/windows, never in the
// one that made the change. Every useSession() call has its own local
// state, so without this a save in one component (e.g. the avatar
// uploader) would leave every other mounted instance (header, page) stale
// until a full reload.
const SESSION_EVENT = "farhaven:session";

export function saveSession(token: string, client: Client) {
  try {
    localStorage.setItem(TOKEN_KEY, token);
    localStorage.setItem(CLIENT_KEY, JSON.stringify(client));
    window.dispatchEvent(new Event(SESSION_EVENT));
  } catch {
    /* storage unavailable, non-fatal */
  }
}

export function clearSession() {
  try {
    localStorage.removeItem(TOKEN_KEY);
    localStorage.removeItem(CLIENT_KEY);
    window.dispatchEvent(new Event(SESSION_EVENT));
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

/** Small hook for header/account UI and the profile page. */
export function useSession() {
  const [client, setClient] = useState<Client | null>(null);
  const [token, setToken] = useState<string | null>(null);
  // localStorage is only readable after mount, so `client === null` is
  // ambiguous between "still loading" and "signed out" until this flips.
  // Pages that redirect on signed-out state must wait for it.
  const [ready, setReady] = useState(false);

  useEffect(() => {
    const session = readSession();
    setClient(session?.client ?? null);
    setToken(session?.token ?? null);
    setReady(true);
    const sync = () => {
      const s = readSession();
      setClient(s?.client ?? null);
      setToken(s?.token ?? null);
    };
    window.addEventListener("storage", sync);
    window.addEventListener(SESSION_EVENT, sync);
    return () => {
      window.removeEventListener("storage", sync);
      window.removeEventListener(SESSION_EVENT, sync);
    };
  }, []);

  const signOut = useCallback(() => {
    clearSession();
    setClient(null);
    setToken(null);
  }, []);

  /** Patches the cached client (e.g. after an avatar change) and persists it. */
  const updateClient = useCallback((patch: Partial<Client>) => {
    setClient((prev) => {
      if (!prev) return prev;
      const next = { ...prev, ...patch };
      const t = readSession()?.token;
      if (t) saveSession(t, next);
      return next;
    });
  }, []);

  return { client, token, ready, signOut, updateClient };
}
