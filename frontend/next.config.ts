import type { NextConfig } from "next";

// Alamat Go API dari sisi server Next.js (SSR & rewrites).
// - Development lokal: http://127.0.0.1:8080
// - Docker Compose (profile app): http://backend:8080 (di-set sebagai build arg + env)
// Catatan: rewrites dievaluasi saat `next build`, jadi untuk output standalone nilai ini
// harus tersedia ketika build.
const backendURL = (process.env.BACKEND_INTERNAL_URL ?? "http://127.0.0.1:8080").replace(
  /\/+$/,
  "",
);

const nextConfig: NextConfig = {
  // Default dari create-next-app (Next.js 16.5). Membaca cookies()/headers() harus
  // dilakukan di dalam <Suspense>; lihat node_modules/next/dist/docs/app/guides/authentication-with-cache-components.md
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

  output: "standalone",
  poweredByHeader: false,

  // Browser selalu memanggil API secara same-origin (/api/v1/...), Next.js meneruskannya ke Go.
  // Cookie sesi menjadi first-party dan tidak perlu CORS.
  async rewrites() {
    return [
      {
        source: "/api/v1/:path*",
        destination: `${backendURL}/api/v1/:path*`,
      },
    ];
  },
};

export default nextConfig;
