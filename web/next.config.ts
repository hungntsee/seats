import type { NextConfig } from "next";

// Under docker compose the browser only ever talks to this app: /api/* is
// proxied to the API container, so there is no CORS to configure and no API
// address baked into the client bundle.
//
// If the API is ever hosted somewhere else, NEXT_PUBLIC_API_BASE_URL is set at
// build time instead, the browser calls it directly, and the rewrite switches
// itself off.
// Read when `next build` runs, not per request: Next resolves rewrites during
// the build and writes them into the routes manifest. In docker compose it is
// a build arg for that reason.
const apiOrigin = process.env.API_ORIGIN ?? "http://localhost:8080";

const nextConfig: NextConfig = {
  reactStrictMode: true,
  // Produces a small self-contained server for the docker image.
  output: "standalone",
  async rewrites() {
    if (process.env.NEXT_PUBLIC_API_BASE_URL) {
      return [];
    }
    return [{ source: "/api/:path*", destination: `${apiOrigin}/api/:path*` }];
  },
};

export default nextConfig;
