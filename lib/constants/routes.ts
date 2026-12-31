/**
 * Single source of truth for app route paths.
 *
 * Always reference routes through this object (e.g. `ROUTES.intro`) instead of
 * hardcoding strings, so a path change only needs to happen in one place.
 */
export const ROUTES = {
  home: "/",
  intro: "/intro",
  products: "/products",
  cart: "/products/cart",
  profile: "/products/profile",
  signIn: "/sign-in",
  signUp: "/sign-up",
} as const;

export type RouteKey = keyof typeof ROUTES;
export type RoutePath = (typeof ROUTES)[RouteKey];

/**
 * Routes, with every page under them, that a user can't stay on after signing out: they are
 * sent to the home page. This list doesn't block access by itself: also wrap the page in
 * components/guards/AuthGuard.
 */
const PROTECTED_ROUTES: readonly RoutePath[] = [ROUTES.profile];

/** Whether `pathname` is a protected route or a page under one. */
export const isProtectedRoute = (pathname: string) =>
  PROTECTED_ROUTES.some((route) => pathname === route || pathname.startsWith(`${route}/`));
