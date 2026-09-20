"use client";

import { useCallback, useEffect, useRef } from "react";

// Cloudflare Turnstile site key (public), inlined at build time. Unset means a
// deploy without a captcha: forms send no token, and the server, which then has
// no secret either, skips the check.
const SITE_KEY = process.env.NEXT_PUBLIC_TURNSTILE_SITE_KEY;
const SCRIPT_SRC = "https://challenges.cloudflare.com/turnstile/v0/api.js?render=explicit";
// An interactive challenge waits on a person, so give it a while before failing.
const SOLVE_TIMEOUT_MS = 60_000;

/** Where the widget shows up on the rare occasions Cloudflare needs a human. It
 *  floats over the page, so the empty slot never adds spacing to a form. */
export const TURNSTILE_SLOT_CLASS = "fixed left-1/2 top-1/2 z-[100] -translate-x-1/2 -translate-y-1/2";

type TurnstileApi = {
  render: (
    container: HTMLElement,
    options: {
      sitekey: string;
      execution: "execute";
      appearance: "interaction-only";
      callback: (token: string) => void;
      "error-callback": () => void;
    },
  ) => string;
  execute: (widgetId: string) => void;
  reset: (widgetId: string) => void;
  remove: (widgetId: string) => void;
};

declare global {
  interface Window {
    turnstile?: TurnstileApi;
  }
}

// One script tag for the page's lifetime, loaded on the first submit rather than
// with the page: the newsletter form sits in the footer of every page, and
// nobody should run a third-party challenge just for opening the site.
let script: Promise<TurnstileApi> | undefined;

function loadTurnstile(): Promise<TurnstileApi> {
  script ??= new Promise<TurnstileApi>((resolve, reject) => {
    const el = document.createElement("script");
    el.src = SCRIPT_SRC;
    el.async = true;
    el.onload = () => {
      if (window.turnstile) {
        resolve(window.turnstile);
        return;
      }
      script = undefined;
      reject(new Error("Turnstile script loaded without window.turnstile"));
    };
    el.onerror = () => {
      script = undefined; // let a later submit try again
      reject(new Error("Turnstile script failed to load"));
    };
    document.head.appendChild(el);
  });
  return script;
}

/**
 * Cloudflare Turnstile for a form. Render `<div ref={slotRef}
 * className={TURNSTILE_SLOT_CLASS} />` inside the form and call `await solve()`
 * in the submit handler: it returns a one-time token to send along with the
 * request (undefined when no site key is configured), or throws when the check
 * cannot be completed. The widget is invisible unless Cloudflare needs the
 * visitor to click. A token is single-use, so every `solve()` asks for a fresh one.
 * `slotRef` is a callback ref, which is what keeps the element out of render.
 */
export function useTurnstile() {
  const container = useRef<HTMLElement | null>(null);
  const slotRef = useCallback((el: HTMLDivElement | null) => {
    container.current = el;
  }, []);
  const widget = useRef<string | null>(null);
  const pending = useRef<{ resolve: (token: string) => void; reject: (error: Error) => void } | null>(null);

  useEffect(
    () => () => {
      if (widget.current) window.turnstile?.remove(widget.current);
      widget.current = null;
    },
    [],
  );

  const solve = useCallback(async (): Promise<string | undefined> => {
    if (!SITE_KEY) return undefined;
    const api = await loadTurnstile();
    const el = container.current;
    if (!el) throw new Error("Turnstile container is not mounted");

    return new Promise<string>((resolve, reject) => {
      const timer = window.setTimeout(() => {
        pending.current = null;
        reject(new Error("Turnstile timed out"));
      }, SOLVE_TIMEOUT_MS);
      pending.current = {
        resolve: (token) => {
          window.clearTimeout(timer);
          resolve(token);
        },
        reject: (error) => {
          window.clearTimeout(timer);
          reject(error);
        },
      };

      if (widget.current === null) {
        widget.current = api.render(el, {
          sitekey: SITE_KEY,
          execution: "execute",
          appearance: "interaction-only",
          callback: (token) => pending.current?.resolve(token),
          "error-callback": () => pending.current?.reject(new Error("Turnstile error")),
        });
      } else {
        api.reset(widget.current);
      }
      api.execute(widget.current);
    });
  }, []);

  return { slotRef, solve };
}
