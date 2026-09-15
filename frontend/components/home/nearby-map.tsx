"use client";

import { useEffect, useRef, useState } from "react";
import { useTranslations } from "next-intl";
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
  const t = useTranslations("home");
  const rootRef = useRef<HTMLDivElement>(null);
  const containerRef = useRef<HTMLDivElement>(null);
  const mapRef = useRef<LeafletMap | null>(null);
  const markerRef = useRef<Marker | null>(null);
  const [status, setStatus] = useState<Status>("idle");
  // Leaflet ships its own tile loader, scroll/resize handlers and a full
  // pane stack; mounting it on page load makes it a scroll-perf tax even
  // while it's far below the fold. Hold off until it's close to view.
  const [inView, setInView] = useState(false);

  useEffect(() => {
    const el = rootRef.current;
    if (!el) return;
    const io = new IntersectionObserver(
      ([entry]) => {
        if (entry.isIntersecting) {
          setInView(true);
          io.disconnect();
        }
      },
      // Generous margin so the leaflet chunk + first tiles finish loading
      // well before the section is on screen — the cost lands during a
      // quiet stretch of scrolling, not as a stutter right as it appears.
      { rootMargin: "1400px" },
    );
    io.observe(el);
    return () => io.disconnect();
  }, []);

  useEffect(() => {
    if (!inView) return;
    let cancelled = false;
    import("leaflet").then((L) => {
      if (cancelled || !containerRef.current || mapRef.current) return;
      // A decorative "trips near you" backdrop, not something to explore.
      // scrollWheelZoom especially matters: with it on, a page scroll that
      // carries the cursor over the map gets swallowed as a zoom, which
      // reloads a whole tile set mid-gesture — the jank you feel scrolling
      // past this section.
      const map = L.map(containerRef.current, {
        zoomControl: false,
        scrollWheelZoom: false,
        doubleClickZoom: false,
        boxZoom: false,
        keyboard: false,
        dragging: false,
        touchZoom: false,
      }).setView(DEFAULT_CENTER, DEFAULT_ZOOM);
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
  }, [inView]);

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
        // Interaction handlers were all off at construction (see the
        // "decorative backdrop" comment above) to keep the pre-permission
        // teaser from trapping page scroll/swipes. Once the visitor has
        // opted in and it's their actual location, it's the section's real
        // content, not a backdrop - so it should behave like a real map:
        // draggable and pinch/double-click zoomable, with visible +/-
        // controls. scrollWheelZoom stays off on purpose - that one's about
        // not trapping mouse-wheel page scroll, unrelated to touch/pinch.
        map.dragging.enable();
        map.touchZoom.enable();
        map.doubleClickZoom.enable();
        map.boxZoom.enable();
        map.keyboard.enable();
        if (!map.zoomControl) {
          map.zoomControl = new L.Control.Zoom().addTo(map);
        }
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
      ref={rootRef}
      className={cn(
        "relative h-[420px] overflow-hidden md:h-[560px]",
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
          // No `filter: blur` here: it forces the whole map region to
          // re-raster on every scroll frame it's in view. The dim scrim +
          // prompt card below already read as "not active yet".
          blurred && "pointer-events-none scale-105",
        )}
      >
        <div ref={containerRef} className="h-full w-full" />
      </div>

      {/* Same film grain the dark panels carry, so the map reads as part of
          the same surface family rather than a dropped-in widget. Plain
          overlay, not `mix-blend-soft-light` — a blend mode over the whole
          map forces it to re-composite on every scroll frame. */}
      <div
        aria-hidden
        className="pointer-events-none absolute inset-0"
        style={{
          opacity: 0.1,
          backgroundImage:
            "url(\"data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='160' height='160'%3E%3Cfilter id='n'%3E%3CfeTurbulence type='fractalNoise' baseFrequency='0.85' numOctaves='2' stitchTiles='stitch'/%3E%3C/filter%3E%3Crect width='100%25' height='100%25' filter='url(%23n)'/%3E%3C/svg%3E\")",
        }}
      />

      {blurred && (
        <div className="absolute inset-0 flex items-center justify-center bg-canvas/55 p-6">
          <div className="flex max-w-xs flex-col items-center gap-3 rounded-2xl border border-hairline bg-popover/95 p-6 text-center shadow-float">
            <span className="flex size-12 items-center justify-center rounded-full bg-rausch text-canvas transition-transform duration-200 hover:scale-105">
              <MapPin className="size-6" />
            </span>
            <p className="text-sm font-medium text-ink">
              {t("mapPrompt")}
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
                t("mapEnable")
              )}
            </button>
          </div>
        </div>
      )}

      {status === "denied" && (
        <p className="absolute bottom-3 left-3 rounded-full bg-popover/90 px-3 py-1 text-xs text-ink-muted shadow-float">
          {t("mapUnavailable")}
        </p>
      )}
    </div>
  );
}
