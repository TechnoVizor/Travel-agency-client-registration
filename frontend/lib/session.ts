"use client";

import { useCallback, useSyncExternalStore } from "react";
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

// --- useSyncExternalStore plumbing --------------------------------------
// localStorage is an external store: reading it during the initial render
// (server or the client's pre-hydration pass) isn't safe, so the previous
// version read it in an effect and setState'd the result - one extra,
// synchronous setState right after mount, on every mounted instance.
// useSyncExternalStore is the pattern React ships for exactly this: read an
// outside store, stay correct across the SSR/hydration boundary, and
// re-render when `sync` (localStorage writes here, another tab's storage
// event) fires, with no user-authored effect+setState at all.

// LOADING marks "haven't checked localStorage yet" (server render + the
// client's first hydration pass) - distinct from a confirmed signed-out
// `null`, so callers (profile page, booking panel) can still tell "still
// loading" from "actually signed out" without an effect of their own.
const LOADING = Symbol("session-loading");
type SessionSnapshot = { token: string; client: Client } | null;

// Cached by the raw localStorage strings rather than recomputed on every
// getSnapshot() call: useSyncExternalStore treats a new object identity as
// a change on every render, so returning a freshly-parsed object each time
// would re-render (and re-run JSON.parse) on every render, not just on an
// actual write.
let cachedRawToken: string | null | typeof LOADING = LOADING;
let cachedRawClient: string | null | typeof LOADING = LOADING;
let cachedSnapshot: SessionSnapshot = null;

function getSessionSnapshot(): SessionSnapshot {
  let rawToken: string | null;
  let rawClient: string | null;
  try {
    rawToken = localStorage.getItem(TOKEN_KEY);
    rawClient = localStorage.getItem(CLIENT_KEY);
  } catch {
    rawToken = null;
    rawClient = null;
  }
  if (rawToken === cachedRawToken && rawClient === cachedRawClient) {
    return cachedSnapshot;
  }
  cachedRawToken = rawToken;
  cachedRawClient = rawClient;
  cachedSnapshot = rawToken && rawClient ? { token: rawToken, client: JSON.parse(rawClient) as Client } : null;
  return cachedSnapshot;
}

function getServerSessionSnapshot(): typeof LOADING {
  return LOADING;
}

function subscribeToSession(onChange: () => void) {
  window.addEventListener("storage", onChange);
  window.addEventListener(SESSION_EVENT, onChange);
  return () => {
    window.removeEventListener("storage", onChange);
    window.removeEventListener(SESSION_EVENT, onChange);
  };
}

/** Small hook for header/account UI and the profile page. */
export function useSession() {
  const snapshot = useSyncExternalStore<SessionSnapshot | typeof LOADING>(
    subscribeToSession,
    getSessionSnapshot,
    getServerSessionSnapshot,
  );
  const ready = snapshot !== LOADING;
  const client = ready && snapshot ? snapshot.client : null;
  const token = ready && snapshot ? snapshot.token : null;

  const signOut = useCallback(() => {
    clearSession();
  }, []);

  /** Patches the cached client (e.g. after an avatar change) and persists it. */
  const updateClient = useCallback((patch: Partial<Client>) => {
    const current = readSession();
    if (!current) return;
    saveSession(current.token, { ...current.client, ...patch });
  }, []);

  return { client, token, ready, signOut, updateClient };
}
