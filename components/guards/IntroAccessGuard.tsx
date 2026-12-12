"use client";

import { useEffect, useSyncExternalStore } from "react";
import { useRouter } from "next/navigation";
import { hasIntroPass } from "@/lib/guards/intro-gate";
import { ROUTES } from "@/lib/constants/routes";

const noopSubscribe = () => () => {};

/**
 * Wraps the intro page. Renders it only while the user holds an intro pass;
 * otherwise (they already left the intro and came back by link, typed URL or
 * back/forward) it redirects to the home page and renders nothing.
 */
export function IntroAccessGuard({ children }: { children: React.ReactNode }) {
  const router = useRouter();
  // Server snapshot is false, so nothing renders until the client has checked.
  const allowed = useSyncExternalStore(noopSubscribe, hasIntroPass, () => false);

  useEffect(() => {
    if (!hasIntroPass()) router.replace(ROUTES.home);
  }, [router]);

  return allowed ? children : null;
}
