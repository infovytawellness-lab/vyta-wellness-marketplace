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
  signIn: "/sign-in",
  signUp: "/sign-up",
} as const;

export type RouteKey = keyof typeof ROUTES;
export type RoutePath = (typeof ROUTES)[RouteKey];
