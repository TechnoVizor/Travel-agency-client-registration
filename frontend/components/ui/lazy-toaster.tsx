"use client";

import { useEffect, useState, type ComponentType } from "react";

// Toasts only appear after something the visitor did, so sonner (~34KB) stays
// out of the first-load bundle. `toast()` calls share the same sonner module,
// so a toast fired right after the chunk lands is still delivered.
//
// Deliberately an effect + import(), not next/dynamic({ ssr: false }): in a
// layout that bails the whole page out to client-side rendering, which
// recreates the header and made the LCP measurement flip between runs.
export function LazyToaster() {
  const [Toaster, setToaster] = useState<ComponentType<{ position: "top-center" }> | null>(null);

  useEffect(() => {
    let cancelled = false;
    import("@/components/ui/sonner").then((m) => {
      if (!cancelled) setToaster(() => m.Toaster);
    });
    return () => {
      cancelled = true;
    };
  }, []);

  return Toaster ? <Toaster position="top-center" /> : null;
}
