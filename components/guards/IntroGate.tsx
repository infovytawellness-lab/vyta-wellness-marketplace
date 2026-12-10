"use client";

import { useEffect } from "react";
import { useRouter } from "next/navigation";
import { consumeIntroRedirect } from "@/lib/guards/intro-gate";
import { ROUTES } from "@/lib/constants/routes";

/**
 * Rendered in the root layout so the intro-gate module is evaluated on the very
 * first page load, whatever page the user lands on. On a first visit or refresh
 * of "/" it replaces the URL with /intro; otherwise it does nothing.
 */
export function IntroGate() {
  const router = useRouter();

  useEffect(() => {
    if (consumeIntroRedirect()) {
      router.replace(ROUTES.intro);
    }
  }, [router]);

  return null;
}
