"use client";

import type { ReactElement, ReactNode } from "react";
import { Tooltip as T } from "@base-ui/react/tooltip";
import { cn } from "@/lib/utils";

/**
 * Small dark tooltip for icon-only controls. Wraps a single element as the
 * trigger, so `<Tooltip label="Home"><Link .../></Tooltip>` just works.
 * Built on @base-ui/react/tooltip, matching the Popover usage elsewhere.
 */
export function TooltipProvider({ children }: { children: ReactNode }) {
  return (
    <T.Provider delay={250} closeDelay={0}>
      {children}
    </T.Provider>
  );
}

export function Tooltip({
  label,
  side = "top",
  sideOffset = 8,
  children,
  className,
}: {
  label: ReactNode;
  side?: "top" | "bottom" | "left" | "right";
  sideOffset?: number;
  children: ReactElement;
  className?: string;
}) {
  if (!label) return children;
  return (
    <T.Root>
      <T.Trigger render={children} />
      <T.Portal>
        <T.Positioner side={side} sideOffset={sideOffset} className="z-50">
          <T.Popup
            style={{ transformOrigin: "var(--transform-origin)" }}
            className={cn(
              "rounded-md bg-ink px-2 py-1 text-xs font-medium text-canvas shadow-float outline-none",
              "transition-[transform,opacity] duration-150 ease-out",
              "data-[starting-style]:scale-95 data-[starting-style]:opacity-0",
              "data-[ending-style]:scale-95 data-[ending-style]:opacity-0",
              className,
            )}
          >
            {label}
          </T.Popup>
        </T.Positioner>
      </T.Portal>
    </T.Root>
  );
}
