import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  output: "standalone",
  turbopack: {
    root: __dirname,
  },
  images: {
    remotePatterns: [
      {
        protocol: "https",
        hostname: "images.unsplash.com",
      },
      {
        protocol: "https",
        hostname: "cdn.pixabay.com",
      },
      // Photos uploaded through the admin's image-picker (Tours/Experiences/
      // Journal) are served by the admin service at this origin.
      {
        protocol: "http",
        hostname: "localhost",
        port: "9033",
        pathname: "/uploads/**",
      },
      // Avatars uploaded from the client profile page, served by the API.
      {
        protocol: "http",
        hostname: "localhost",
        port: "8080",
        pathname: "/uploads/**",
      },
    ],
  },
};

export default nextConfig;
