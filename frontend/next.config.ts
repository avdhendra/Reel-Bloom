import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  /* config options here */
    async redirects() {
    return [
      {
        source: "/",       // when user visits the root page
        destination: "/sign-in", // redirect to signin (or /login)
        permanent: false,  // 307 redirect (change to true for 308 permanent)
      },
    ];
  },
};

export default nextConfig;
