"use client";

import { ROUTES } from "@/lib/constants/routes";

/**
 * Decides — exactly once per full document load — whether the user should be
 * sent from the home page to the intro page.
 *
 * Redirect to /intro when the document was loaded at "/" and either:
 *   - it is the first visit in this browser tab session, or
 *   - the page was refreshed (reload).
 *
 * No redirect when:
 *   - the user reaches "/" through client-side navigation (<Link>, router.push, ...)
 *   - the user types/edits the URL to "/" after already visiting the site in this tab
 *   - the user arrives via browser back/forward
 *
 * This module is evaluated once when the client bundle boots (it is imported by
 * the root layout), so the values below reflect the *landing* URL, not later
 * client-side navigations.
 */

const VISITED_KEY = "vyta:visited";

function computeShouldShowIntro(): boolean {
  if (typeof window === "undefined") return false;

  const nav = performance.getEntriesByType("navigation")[0] as
    | PerformanceNavigationTiming
    | undefined;
  const isReload = nav?.type === "reload";

  let hasVisited = false;
  try {
    hasVisited = sessionStorage.getItem(VISITED_KEY) === "1";
    sessionStorage.setItem(VISITED_KEY, "1");
  } catch {
    // sessionStorage unavailable (privacy mode etc.) — treat as first visit.
  }

  return window.location.pathname === ROUTES.home && (isReload || !hasVisited);
}

let shouldShowIntro = computeShouldShowIntro();

/** Returns true at most once per document load. */
export function consumeIntroRedirect(): boolean {
  const result = shouldShowIntro;
  shouldShowIntro = false;
  return result;
}
