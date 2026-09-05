"use client";

import { useEffect, useRef, useState } from "react";
import type { Map as LeafletMap, Marker } from "leaflet";
import "leaflet/dist/leaflet.css";
import { Loader2, MapPin } from "lucide-react";
import { buttonVariants } from "@/components/ui/button";
import { cn } from "@/lib/utils";

const DEFAULT_CENTER: [number, number] = [38.7223, -9.1393]; // Lisbon
const DEFAULT_ZOOM = 4;

// A pulsing rausch dot instead of Leaflet's default marker images, which
// need extra bundler config to resolve under Next.js.
const YOU_ARE_HERE_HTML = `
  <span class="relative flex size-4">
    <span class="absolute inline-flex h-full w-full animate-ping rounded-full bg-rausch opacity-75"></span>
    <span class="relative inline-flex size-4 rounded-full border-2 border-white bg-rausch shadow"></span>
  </span>
`;

type Status = "idle" | "locating" | "granted" | "denied";

export function NearbyMap({ className }: { className?: string } = {}) {
  const containerRef = useRef<HTMLDivElement>(null);
  const mapRef = useRef<LeafletMap | null>(null);
  const markerRef = useRef<Marker | null>(null);
  const [status, setStatus] = useState<Status>("idle");

  useEffect(() => {
    let cancelled = false;
    import("leaflet").then((L) => {
      if (cancelled || !containerRef.current || mapRef.current) return;
      const map = L.map(containerRef.current, { zoomControl: false }).setView(
        DEFAULT_CENTER,
        DEFAULT_ZOOM,
      );
      L.tileLayer("https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png", {
        attribution: "&copy; OpenStreetMap contributors",
        maxZoom: 18,
      }).addTo(map);
      mapRef.current = map;
    });
    return () => {
      cancelled = true;
      mapRef.current?.remove();
      mapRef.current = null;
    };
  }, []);

  // Only fires the browser's location permission prompt on explicit click,
  // never automatically.
  const enableLocation = () => {
    if (!navigator.geolocation) {
      setStatus("denied");
      return;
    }
    setStatus("locating");
    navigator.geolocation.getCurrentPosition(
      async (pos) => {
        const L = await import("leaflet");
        const { latitude, longitude } = pos.coords;
        const map = mapRef.current;
        if (!map) return;
        // setView, not flyTo: flyTo's easing rides on requestAnimationFrame,
        // which stalls indefinitely in some throttled/background-tab states
        // and silently leaves the map on the old view.
        map.setView([latitude, longitude], 12);
        const icon = L.divIcon({
          className: "",
          html: YOU_ARE_HERE_HTML,
          iconSize: [16, 16],
          iconAnchor: [8, 8],
        });
        markerRef.current?.remove();
        markerRef.current = L.marker([latitude, longitude], { icon }).addTo(map);
        setStatus("granted");
      },
      () => setStatus("denied"),
      { timeout: 8000 },
    );
  };

  const blurred = status === "idle" || status === "locating";

  return (
    <div
      className={cn(
        "relative h-[480px] overflow-hidden rounded-2xl border border-hairline md:h-[640px]",
        className,
      )}
    >
      {/* Leaflet mutates this element's classList/style directly (adds
          leaflet-container, zoom-animation classes, etc). Giving it a
          React-managed className that changes with state would wipe those
          out on every re-render, so the blur/scale effect lives on a
          wrapper instead and this inner div's className never changes.
          `isolate` keeps it a permanent stacking context: Leaflet's panes
          carry real z-index values that otherwise leak past this wrapper
          once it has no transform/filter of its own (e.g. once unblurred)
          and cover the sibling overlay/note elements below. */}
      <div
        className={cn(
          "isolate h-full w-full transition-all duration-500",
          blurred && "pointer-events-none scale-105 blur-md",
        )}
      >
        <div ref={containerRef} className="h-full w-full" />
      </div>

      {blurred && (
        <div className="absolute inset-0 flex items-center justify-center bg-canvas/40 p-6">
          <div className="flex max-w-xs flex-col items-center gap-3 rounded-2xl border border-hairline bg-white/95 p-6 text-center shadow-float">
            <span className="flex size-12 items-center justify-center rounded-full bg-rausch text-white">
              <MapPin className="size-6" />
            </span>
            <p className="text-sm font-medium text-ink">
              Allow location access to see trips near you
            </p>
            <button
              type="button"
              onClick={enableLocation}
              disabled={status === "locating"}
              className={cn(buttonVariants({ size: "pill" }), "mt-1")}
            >
              {status === "locating" ? (
                <Loader2 className="size-4 animate-spin" />
              ) : (
                "Enable location"
              )}
            </button>
          </div>
        </div>
      )}

      {status === "denied" && (
        <p className="absolute bottom-3 left-3 rounded-full bg-white/90 px-3 py-1 text-xs text-ink-muted shadow-float">
          Location unavailable, showing Lisbon
        </p>
      )}
    </div>
  );
}
