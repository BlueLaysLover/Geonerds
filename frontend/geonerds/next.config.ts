import type { NextConfig } from "next";

const backendUrl = process.env.NEXT_PUBLIC_API_BASE || "http://localhost:8080";

const nextConfig: NextConfig = {
  // Rewrites proxy API/WS calls through Next.js in local dev.
  // In production on Vercel the frontend calls the backend directly via NEXT_PUBLIC_API_BASE.
  async rewrites() {
    return [
      { source: "/api/:path*", destination: `${backendUrl}/api/:path*` },
      { source: "/ws", destination: `${backendUrl}/ws` },
    ];
  },
  images: {
    remotePatterns: [
      { protocol: "https", hostname: "flagcdn.com" },
    ],
  },
};

export default nextConfig;
