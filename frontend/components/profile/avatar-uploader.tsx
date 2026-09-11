"use client";

import { useRef, useState } from "react";
import { useTranslations } from "next-intl";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { ApiError, meApi } from "@/lib/api";
import { useSession } from "@/lib/session";

export function AvatarUploader() {
  const t = useTranslations("profile");
  const { client, token, updateClient } = useSession();
  const inputRef = useRef<HTMLInputElement>(null);
  const [busy, setBusy] = useState(false);

  if (!client || !token) return null;

  async function onFileChosen(e: React.ChangeEvent<HTMLInputElement>) {
    const file = e.target.files?.[0];
    e.target.value = "";
    if (!file) return;
    setBusy(true);
    try {
      const { avatarUrl } = await meApi.uploadAvatar(token!, file);
      updateClient({ avatarUrl });
      toast.success(t("photoUpdated"));
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : t("photoUploadError"));
    } finally {
      setBusy(false);
    }
  }

  async function onReset() {
    setBusy(true);
    try {
      await meApi.resetAvatar(token!);
      updateClient({ avatarUrl: "" });
      toast.success(t("photoRemoved"));
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : t("photoRemoveError"));
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="flex items-center gap-5">
      {client.avatarUrl ? (
        // eslint-disable-next-line @next/next/no-img-element
        <img
          src={client.avatarUrl}
          alt=""
          className="size-20 rounded-full border border-hairline object-cover"
        />
      ) : (
        <span className="flex size-20 items-center justify-center rounded-full bg-rausch text-2xl font-semibold text-canvas">
          {client.fullName.charAt(0).toUpperCase()}
        </span>
      )}

      <div className="flex flex-col gap-2">
        <div className="flex gap-2">
          <Button
            type="button"
            variant="outline"
            size="pill"
            disabled={busy}
            onClick={() => inputRef.current?.click()}
          >
            {t("changePhoto")}
          </Button>
          {client.avatarUrl && (
            <Button type="button" variant="ghost" size="pill" disabled={busy} onClick={onReset}>
              {t("removePhoto")}
            </Button>
          )}
        </div>
        <p className="text-xs text-ink-muted">{t("photoHint")}</p>
        <input
          ref={inputRef}
          type="file"
          accept="image/jpeg,image/png,image/webp,image/gif"
          className="hidden"
          onChange={onFileChosen}
        />
      </div>
    </div>
  );
}
