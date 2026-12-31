"use client";

import { useEffect } from "react";
import { useRouter } from "next/navigation";
import { isSignedIn, useIsSignedIn } from "@/lib/store/authStore";
import { ROUTES } from "@/lib/constants/routes";

/**
 * Wraps a page that needs a signed-in user. Anyone else is sent to the home page and sees
 * nothing of it, also when the session ends while the page is open.
 *
 * Add the page to PROTECTED_ROUTES in lib/constants/routes.ts too.
 */
export function AuthGuard({ children }: { children: React.ReactNode }) {
  const router = useRouter();
  // False on the server and during hydration, so nothing renders until the client has checked.
  const allowed = useIsSignedIn();

  useEffect(() => {
    // Reads the store itself: `allowed` is still false right after hydration for everyone.
    if (!isSignedIn()) router.replace(ROUTES.home);
  }, [allowed, router]);

  return allowed ? children : null;
}
