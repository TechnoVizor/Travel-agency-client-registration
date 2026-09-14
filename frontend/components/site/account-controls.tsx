"use client";

import { Link } from "@/lib/i18n/navigation";
import { useTranslations } from "next-intl";
import { Button, buttonVariants } from "@/components/ui/button";
import type { Client } from "@/lib/types";
import { cn } from "@/lib/utils";

export function AccountControls({
  client,
  signOut,
  className,
}: {
  client: Client | null;
  signOut: () => void;
  className?: string;
}) {
  const t = useTranslations("nav");
  return (
    <div className={cn("flex gap-3", className)}>
      {client ? (
        <>
          <Link
            href="/profile"
            className="flex items-center gap-2 rounded-full py-1 pl-1 pr-3 text-sm text-ink-muted transition-colors hover:bg-surface-soft hover:text-ink"
          >
            {client.avatarUrl ? (
              // eslint-disable-next-line @next/next/no-img-element
              <img
                src={client.avatarUrl}
                alt=""
                className="size-7 rounded-full object-cover"
              />
            ) : (
              <span className="flex size-7 items-center justify-center rounded-full bg-rausch text-xs font-semibold text-canvas">
                {client.fullName.charAt(0).toUpperCase()}
              </span>
            )}
            {client.fullName.split(" ")[0]}
          </Link>
          <Button variant="outline" size="pill" onClick={signOut}>
            {t("signOut")}
          </Button>
        </>
      ) : (
        <>
          <Link href="/login" className={cn(buttonVariants({ variant: "outline", size: "pill" }))}>
            {t("logIn")}
          </Link>
          <Link
            href="/register"
            className={cn(buttonVariants({ size: "pill" }), "hover:bg-rausch-active")}
          >
            {t("register")}
          </Link>
        </>
      )}
    </div>
  );
}
