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
  },
} as const;
