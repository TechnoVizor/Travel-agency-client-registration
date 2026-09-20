"use client";

import { useEffect, useRef } from "react";
import { useLocale, useTranslations } from "next-intl";
import { useTheme } from "next-themes";
import { toast } from "sonner";
import { ApiError, authApi } from "@/lib/api";
import { useRouter } from "@/lib/i18n/navigation";
import { saveSession } from "@/lib/session";

// Public OAuth client ID, inlined at build time. Unset (a deploy that has not
// configured Google yet) renders nothing at all, not a dead button.
const CLIENT_ID = process.env.NEXT_PUBLIC_GOOGLE_CLIENT_ID;
const GSI_SRC = "https://accounts.google.com/gsi/client";
const MAX_WIDTH = 400; // Google's cap for renderButton

type GoogleId = {
  initialize: (config: {
    client_id: string;
    callback: (response: { credential: string }) => void;
  }) => void;
  renderButton: (parent: HTMLElement, options: Record<string, string | number>) => void;
};

declare global {
  interface Window {
    google?: { accounts: { id: GoogleId } };
  }
}

// One script tag and one initialize() for the page's lifetime (Google's docs
// say to call initialize once), so the callback goes through a module-level
// handler that whichever GoogleButton is mounted keeps pointing at itself.
const handler: { onCredential?: (credential: string) => void } = {};
let gsi: Promise<GoogleId> | undefined;

function loadGsi(clientId: string): Promise<GoogleId> {
  gsi ??= new Promise<GoogleId>((resolve, reject) => {
    const script = document.createElement("script");
    script.src = GSI_SRC;
    script.async = true;
    script.onload = () => {
      const id = window.google?.accounts.id;
      if (!id) {
        gsi = undefined;
        reject(new Error("Google Identity script loaded without window.google"));
        return;
      }
      id.initialize({
        client_id: clientId,
        callback: (response) => handler.onCredential?.(response.credential),
      });
      resolve(id);
    };
    script.onerror = () => {
      gsi = undefined; // let a later mount try again
      reject(new Error("Google Identity script failed to load"));
    };
    document.head.appendChild(script);
  });
  return gsi;
}

export function GoogleButton() {
  const t = useTranslations("forms");
  const router = useRouter();
  const locale = useLocale();
  const { resolvedTheme } = useTheme();
  const slot = useRef<HTMLDivElement>(null);

  useEffect(() => {
    handler.onCredential = async (credential) => {
      try {
        const res = await authApi.google({ credential });
        saveSession(res.token, res.client);
        toast.success(t("loginDoneTitle"));
        router.push("/");
      } catch (err) {
        toast.error(err instanceof ApiError ? err.message : t("submitError"));
      }
    };
  }, [t, router]);

  useEffect(() => {
    if (!CLIENT_ID) return;
    let cancelled = false;
    loadGsi(CLIENT_ID)
      .then((id) => {
        const el = slot.current;
        if (cancelled || !el) return;
        el.replaceChildren();
        // ponytail: the width is measured when the button renders, not on
        // window resize. Re-render on resize if a fixed width ever looks off.
        id.renderButton(el, {
          type: "standard",
          text: "continue_with",
          shape: "rectangular",
          size: "large",
          logo_alignment: "left",
          theme: resolvedTheme === "dark" ? "filled_black" : "outline",
          width: Math.min(Math.round(el.clientWidth) || MAX_WIDTH, MAX_WIDTH),
          locale,
        });
      })
      .catch(() => {
        // Script blocked (ad blocker, tracking protection): the email and
        // password form below still works.
      });
    return () => {
      cancelled = true;
    };
  }, [locale, resolvedTheme]);

  if (!CLIENT_ID) return null;

  return (
    <>
      <div ref={slot} className="min-h-10" />
      <div className="flex items-center gap-3 text-[13px] text-ink-muted">
        <span className="h-px flex-1 bg-hairline" />
        {t("orDivider")}
        <span className="h-px flex-1 bg-hairline" />
      </div>
    </>
  );
}
