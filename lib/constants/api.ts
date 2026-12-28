import type { OAuthProvider } from "@/lib/types/auth";

/**
 * API endpoint paths, relative to the API base URL (NEXT_PUBLIC_API_BASE_URL).
 *
 * Always reference endpoints through this object instead of hardcoding strings,
 * so a path change only needs to happen in one place.
 */
export const API_ROUTES = {
  auth: {
    register: "/api/v1/auth/register",
    login: "/api/v1/auth/login",
    /** Sign in with a provider's ID token, e.g. /api/v1/auth/oauth/google */
    oauth: (provider: OAuthProvider) => `/api/v1/auth/oauth/${provider}`,
  },
  product: {
    /** GET: category tree in the storefront format */
    categoryTree: "/api/v1/categories/tree?format=storefront",
  },
} as const;
