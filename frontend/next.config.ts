import type { NextConfig } from "next";
import createNextIntlPlugin from "next-intl/plugin";

const withNextIntl = createNextIntlPlugin("./lib/i18n/request.ts");

// Uploaded photos (admin image-picker) and avatars (client profile) are served
// by the admin and API containers. Derive the allowed <Image> hosts from the
// same env the browser uses to reach them, so a prod deploy only has to set
// NEXT_PUBLIC_API_URL / NEXT_PUBLIC_ADMIN_URL instead of editing this file.
const API_URL = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";
const ADMIN_URL = process.env.NEXT_PUBLIC_ADMIN_URL ?? "http://localhost:9033";

function uploadsPattern(base: string) {
  const u = new URL(base);
  return {
    protocol: u.protocol.replace(":", "") as "http" | "https",
    hostname: u.hostname,
    port: u.port || undefined,
    pathname: "/uploads/**",
  };
}

const nextConfig: NextConfig = {
  output: "standalone",
  turbopack: {
    root: __dirname,
  },
  images: {
    // 60 is used by the hero posters; 75 is the default everything else uses.
    qualities: [60, 75],
    remotePatterns: [
      { protocol: "https", hostname: "images.unsplash.com" },
      { protocol: "https", hostname: "cdn.pixabay.com" },
      // Viator-synced tour photos (see database.SyncViatorTours): the sandbox API
      // returns hare-media-cdn, the live API media-cdn, and the CDN redirects its
      // smaller variants to dynamic-media-cdn.
      { protocol: "https", hostname: "hare-media-cdn.tripadvisor.com" },
      { protocol: "https", hostname: "media-cdn.tripadvisor.com" },
      { protocol: "https", hostname: "dynamic-media-cdn.tripadvisor.com" },
      uploadsPattern(ADMIN_URL),
      uploadsPattern(API_URL),
    ],
  },
};

export default withNextIntl(nextConfig);
