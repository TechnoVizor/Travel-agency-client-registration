"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import { useTranslations } from "next-intl";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { ApiError, authApi } from "@/lib/api";
import { useRouter } from "@/lib/i18n/navigation";
import { saveSession } from "@/lib/session";

// Public OAuth client ID, inlined at build time. Unset (a deploy that has not
// configured Google yet) renders nothing at all, not a dead button.
const CLIENT_ID = process.env.NEXT_PUBLIC_GOOGLE_CLIENT_ID;
const GSI_SRC = "https://accounts.google.com/gsi/client";

type CodeClient = { requestCode: () => void };
type GoogleOauth2 = {
  initCodeClient: (config: {
    client_id: string;
    scope: string;
    ux_mode: "popup";
    callback: (response: { code?: string; error?: string }) => void;
    error_callback: (error: { type?: string }) => void;
  }) => CodeClient;
};

declare global {
  interface Window {
    google?: { accounts: { oauth2?: GoogleOauth2 } };
  }
}

// One script tag for the page's lifetime, shared by every mounted button. It is
// only fetched once the visitor shows intent (hover, focus, touch or click on
// the button), not on page load: loading it contacts Google, and a visitor who
// never touches the button should not have their IP sent there.
let gsi: Promise<GoogleOauth2> | undefined;

function loadGsi(): Promise<GoogleOauth2> {
  gsi ??= new Promise<GoogleOauth2>((resolve, reject) => {
    const script = document.createElement("script");
    script.src = GSI_SRC;
    script.async = true;
    script.onload = () => {
      const oauth2 = window.google?.accounts.oauth2;
      if (!oauth2) {
        gsi = undefined;
        reject(new Error("Google Identity script loaded without oauth2"));
        return;
      }
      resolve(oauth2);
    };
    script.onerror = () => {
      gsi = undefined; // let a later mount try again
      reject(new Error("Google Identity script failed to load"));
    };
    document.head.appendChild(script);
  });
  return gsi;
}

// Google's brand mark: the standard four-colour "G", which its guidelines do
// not allow recoloring or resizing out of proportion.
function GoogleG() {
  return (
    <svg viewBox="0 0 24 24" className="size-4" aria-hidden>
      <path
        fill="#4285F4"
        d="M22.56 12.25c0-.78-.07-1.53-.2-2.25H12v4.26h5.92a5.06 5.06 0 0 1-2.2 3.32v2.77h3.57c2.08-1.92 3.28-4.74 3.28-8.1Z"
      />
      <path
        fill="#34A853"
        d="M12 23c2.97 0 5.46-.98 7.28-2.66l-3.57-2.77c-.98.66-2.23 1.06-3.71 1.06-2.86 0-5.29-1.93-6.16-4.53H2.18v2.84A11 11 0 0 0 12 23Z"
      />
      <path
        fill="#FBBC05"
        d="M5.84 14.1a6.6 6.6 0 0 1 0-4.2V7.06H2.18a11 11 0 0 0 0 9.88l3.66-2.84Z"
      />
      <path
        fill="#EA4335"
        d="M12 5.38c1.62 0 3.06.56 4.21 1.64l3.15-3.15C17.45 2.09 14.97 1 12 1A11 11 0 0 0 2.18 7.06l3.66 2.84C6.71 7.3 9.14 5.38 12 5.38Z"
      />
    </svg>
  );
}

// Our own button (site design), driving Google's popup authorization-code flow:
// the click opens Google's popup, the browser gets a one-time code, and the
// backend redeems it (POST /auth/google) for the user's identity.
export function GoogleButton() {
  const t = useTranslations("forms");
  const router = useRouter();
  const client = useRef<CodeClient | null>(null);
  const warmed = useRef(false);
  const pendingClick = useRef(false);
  const mounted = useRef(true);
  const [busy, setBusy] = useState(false);
  const [failed, setFailed] = useState(false);

  // The Google client is created once; its callbacks read the latest t/router
  // through this ref instead of forcing a re-init on every render.
  const latest = useRef({ t, router });
  useEffect(() => {
    latest.current = { t, router };
  });

  useEffect(() => {
    mounted.current = true;
    return () => {
      mounted.current = false;
    };
  }, []);

  const warm = useCallback(() => {
    if (!CLIENT_ID || warmed.current) return;
    warmed.current = true;
    loadGsi()
      .then((oauth2) => {
        if (!mounted.current) return;
        client.current = oauth2.initCodeClient({
          client_id: CLIENT_ID,
          scope: "openid email profile",
          ux_mode: "popup",
          callback: async (response) => {
            const { t, router } = latest.current;
            if (!response.code) {
              setBusy(false); // the user declined in the popup
              return;
            }
            try {
              const res = await authApi.google({ code: response.code });
              saveSession(res.token, res.client);
              toast.success(t("loginDoneTitle"));
              router.push("/");
            } catch (err) {
              toast.error(err instanceof ApiError ? err.message : t("submitError"));
              setBusy(false);
            }
          },
          error_callback: (error) => {
            setBusy(false);
            // Closing the popup is the user changing their mind, not an error.
            if (error.type !== "popup_closed") toast.error(latest.current.t("submitError"));
          },
        });
        // A click that arrived before the script did: open the popup now (the
        // click's user activation is still fresh for a few seconds).
        if (pendingClick.current) {
          pendingClick.current = false;
          client.current.requestCode();
        }
      })
      .catch(() => {
        // Script blocked (ad blocker, tracking protection): drop the button so
        // nothing dead is shown, the email and password form still works.
        pendingClick.current = false;
        if (mounted.current) setFailed(true);
      });
  }, []);

  if (!CLIENT_ID || failed) return null;

  return (
    <>
      <Button
        type="button"
        variant="outline"
        size="cta"
        className="w-full gap-2.5"
        disabled={busy}
        onPointerEnter={warm}
        onFocus={warm}
        onTouchStart={warm}
        onClick={() => {
          if (busy) return;
          setBusy(true);
          if (client.current) {
            // Must run inside the click handler or the browser blocks the popup.
            client.current.requestCode();
            return;
          }
          pendingClick.current = true;
          warm();
        }}
      >
        <GoogleG />
        {busy ? t("loggingIn") : t("continueWithGoogle")}
      </Button>
      <div className="flex items-center gap-3 text-[13px] text-ink-muted">
        <span className="h-px flex-1 bg-hairline" />
        {t("orDivider")}
        <span className="h-px flex-1 bg-hairline" />
      </div>
    </>
  );
}
