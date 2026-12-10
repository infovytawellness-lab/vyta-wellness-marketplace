"use client";

import { useEffect } from "react";
import { usePathname, useRouter } from "next/navigation";
import { consumeIntroRedirect, revokeIntroPass } from "@/lib/guards/intro-gate";
import { ROUTES } from "@/lib/constants/routes";

/** Last pathname seen; module-level so React Strict Mode's double effect run doesn't reset it. */
let lastPathname: string | null = null;

/**
 * Rendered in the root layout so the intro-gate module is evaluated on the very
 * first page load, whatever page the user lands on. On a first visit or refresh
 * of "/" it replaces the URL with /intro. When the user navigates away from
 * /intro it revokes intro access (see IntroAccessGuard).
 */
export function IntroGate() {
  const router = useRouter();
  const pathname = usePathname();

  useEffect(() => {
    if (lastPathname === ROUTES.intro && pathname !== ROUTES.intro) {
      revokeIntroPass();
    }
    lastPathname = pathname;

    if (consumeIntroRedirect()) {
      router.replace(ROUTES.intro);
    }
  }, [pathname, router]);

  return null;
}
