/**
 * The one place the app reads environment variables. See .env.example for what each means.
 *
 * NEXT_PUBLIC_* values are written out as `process.env.NEXT_PUBLIC_X` on purpose: Next.js
 * only copies them into the browser bundle when referenced literally like that.
 * Server-only values are getters, so they're read when used (at request time on dynamic
 * routes) and a missing secret fails where it's needed, not on import.
 */

const required = (name: string, value: string | undefined): string => {
  if (!value) throw new Error(`Missing environment variable ${name}. See .env.example.`);
  return value;
};

/** Safe in client and server code. */
export const publicEnv = {
  appUrl: process.env.NEXT_PUBLIC_APP_URL ?? "",
  apiBaseUrl: process.env.NEXT_PUBLIC_API_BASE_URL ?? "",
  /** OAuth client ID for Google sign-in. Not a secret. Blank hides the Google button. */
  googleClientId: process.env.NEXT_PUBLIC_GOOGLE_CLIENT_ID ?? "",
} as const;

/** Server code only: these are empty in the browser, and some are secrets. */
export const serverEnv = {
  get apiBaseUrl() {
    return required(
      "API_BASE_URL or NEXT_PUBLIC_API_BASE_URL",
      process.env.API_BASE_URL || process.env.NEXT_PUBLIC_API_BASE_URL,
    );
  },
  get apiKey() {
    return process.env.API_KEY ?? "";
  },
  get apiTimeoutMs() {
    return Number(process.env.API_TIMEOUT_MS) || 10_000;
  },
  get authSecret() {
    return required("AUTH_SECRET", process.env.AUTH_SECRET);
  },
};
