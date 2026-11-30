import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  /* config options here */
  // Allow phones/other devices on the LAN to load dev assets (JS, HMR).
  // Without this, the page HTML loads but client JS is blocked, so the
  // 3D canvas never mounts.
  allowedDevOrigins: ["192.168.1.12", "192.168.*.*"],
  experimental: {
    agentFeedback: true,
  },
  cacheComponents: true,
  partialPrefetching: true,
  turbopack: {
    rules: {
      "*.css": {
        loaders: ["@tailwindcss/turbopack"],
        as: "*.css",
      },
    },
  },
};

export default nextConfig;
