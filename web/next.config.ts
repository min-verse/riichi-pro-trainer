import type { NextConfig } from "next";

// The browser only ever talks to the Next.js server (same origin). Requests to
// /api/* are forwarded to the Go API, so there is no CORS to configure.
// API_URL is read when the app is built: docker-compose sets it to the
// service name (http://api:8080); `npm run dev` uses localhost.
const apiUrl = process.env.API_URL ?? "http://localhost:8080";

const nextConfig: NextConfig = {
  output: "standalone", // a small self-contained server for the Docker image
  async rewrites() {
    return [{ source: "/api/:path*", destination: `${apiUrl}/api/:path*` }];
  },
};

export default nextConfig;
