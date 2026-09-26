"use client";

import { useEffect, useRef } from "react";
import type { Map as LeafletMap } from "leaflet";
import "leaflet/dist/leaflet.css";

// A small pin instead of Leaflet's default marker images, which need extra
// bundler config to resolve under Next.js. Monochrome to match the site.
const PIN_HTML = `
  <span class="relative flex size-3.5">
    <span class="relative inline-flex size-3.5 rounded-full border-2 border-white bg-ink shadow"></span>
  </span>
`;

/**
 * A quiet, fixed location map for the tour detail page. Unlike the home
 * page's NearbyMap it never asks for geolocation and never pans. It just
 * shows where the trip happens. Scroll-wheel zoom is off so the map
 * doesn't trap the page scroll; the +/- control and drag still work.
 */
export function TourMap({
  coords,
  label,
  zoom = 12,
}: {
  coords: [number, number];
  label: string;
  zoom?: number;
}) {
  const containerRef = useRef<HTMLDivElement>(null);
  const mapRef = useRef<LeafletMap | null>(null);

  useEffect(() => {
    let cancelled = false;
    import("leaflet").then((L) => {
      if (cancelled || !containerRef.current || mapRef.current) return;
      const map = L.map(containerRef.current, {
        zoomControl: true,
        scrollWheelZoom: false,
      }).setView(coords, zoom);
      L.tileLayer("https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png", {
        maxZoom: 18,
        attribution:
          '&copy; <a href="https://www.openstreetmap.org/copyright" target="_blank" rel="noopener noreferrer">OpenStreetMap</a> contributors',
      }).addTo(map);
      L.marker(coords, {
        icon: L.divIcon({
          className: "",
          html: PIN_HTML,
          iconSize: [14, 14],
          iconAnchor: [7, 7],
        }),
        keyboard: false,
        alt: label,
      }).addTo(map);
      mapRef.current = map;
    });
    return () => {
      cancelled = true;
      mapRef.current?.remove();
      mapRef.current = null;
    };
  }, [coords, zoom, label]);

  return (
    <div className="relative h-[360px] overflow-hidden rounded-lg border border-hairline">
      <div ref={containerRef} className="isolate h-full w-full" />
      {/* Same film grain the dark panels carry. */}
      <div
        aria-hidden
        className="pointer-events-none absolute inset-0 mix-blend-soft-light"
        style={{
          opacity: 0.45,
          backgroundImage:
            "url(\"data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='160' height='160'%3E%3Cfilter id='n'%3E%3CfeTurbulence type='fractalNoise' baseFrequency='0.85' numOctaves='2' stitchTiles='stitch'/%3E%3C/filter%3E%3Crect width='100%25' height='100%25' filter='url(%23n)'/%3E%3C/svg%3E\")",
        }}
      />
    </div>
  );
}
