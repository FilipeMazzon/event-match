// Browser requests to /api/* are proxied to the Go API, so the web app and the API
// share the same origin (no CORS needed). Point API_URL elsewhere in other environments:
// it is read by `next build` (rewrites are baked into the build), not when the server starts.
const apiUrl = process.env.API_URL ?? "http://localhost:8080";

/** @type {import('next').NextConfig} */
const nextConfig = {
  reactStrictMode: true,
  // The Docker image runs the self-contained server emitted by standalone output (see Dockerfile).
  output: process.env.NEXT_OUTPUT === "standalone" ? "standalone" : undefined,
  async rewrites() {
    return [{ source: "/api/:path*", destination: `${apiUrl}/api/:path*` }];
  },
};

export default nextConfig;

