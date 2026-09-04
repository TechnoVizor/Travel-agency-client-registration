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
      // Photos uploaded through the admin's image-picker (Tours/Experiences/
      // Journal) are served by the admin service at this origin.
      {
        protocol: "http",
        hostname: "localhost",
        port: "9033",
        pathname: "/uploads/**",
      },
    ],
  },
};

export default nextConfig;
