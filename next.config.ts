import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  /* config options here */
  // Allow phones/other devices on the LAN to load dev assets (JS, HMR).
  // Without this, the page HTML loads but client JS is blocked, so the
  // page never becomes interactive.
  allowedDevOrigins: ["192.168.1.12", "192.168.*.*"],
  experimental: {
    agentFeedback: true,
  },
  images: {
    // Product images returned by the API (Cloudflare R2 bucket).
    remotePatterns: [
      new URL("https://pub-20541a6625574914add2aee45e8d6bfb.r2.dev/product-images/**"),
    ],
  },
  // The home page lives in app/(home)/home: see the layout there for why.
  rewrites: async () => ({
    beforeFiles: [{ source: "/", destination: "/home" }],
    afterFiles: [],
    fallback: [],
  }),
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
