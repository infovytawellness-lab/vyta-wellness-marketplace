"use client";

import { ROUTES } from "@/lib/constants/routes";

/**
 * Decides — exactly once per full document load — whether the user should be
 * sent from the home page to the intro page, and whether the intro page may be
 * shown at all.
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
 * Intro access ("intro pass"):
 *   - Granted when the gate redirects "/" → /intro, or when the very first page
 *     of the tab session is /intro itself.
 *   - Kept while the user stays on /intro (a reload of /intro is fine).
 *   - Revoked as soon as the user leaves /intro, by client-side navigation or by
 *     loading any other URL. After that, /intro (via <Link>, router.push, typed
 *     URL or back/forward) redirects to "/" — until the next home-page reload
 *     grants a new pass.
 *
 * This module is evaluated once when the client bundle boots (it is imported by
 * the root layout), so the values below reflect the *landing* URL, not later
 * client-side navigations.
 */

const VISITED_KEY = "vyta:visited";
const INTRO_PASS_KEY = "vyta:intro-pass";

/** Fallback when sessionStorage is unavailable (privacy mode etc.). */
let memoryIntroPass = false;

function setIntroPass(value: boolean) {
  memoryIntroPass = value;
  try {
    if (value) sessionStorage.setItem(INTRO_PASS_KEY, "1");
    else sessionStorage.removeItem(INTRO_PASS_KEY);
  } catch {
    // ignore — memory fallback is used
  }
}

/** Whether the intro page may currently be shown. */
export function hasIntroPass(): boolean {
  if (typeof window === "undefined") return false;
  try {
    return sessionStorage.getItem(INTRO_PASS_KEY) === "1";
  } catch {
    return memoryIntroPass;
  }
}

/** Call when the user leaves the intro page. */
export function revokeIntroPass() {
  setIntroPass(false);
}

function computeShouldShowIntro(): boolean {
  if (typeof window === "undefined") return false;

  const nav = performance.getEntriesByType("navigation")[0] as
    | PerformanceNavigationTiming
    | undefined;
  const isReload = nav?.type === "reload";
  const path = window.location.pathname;

  let hasVisited = false;
  try {
    hasVisited = sessionStorage.getItem(VISITED_KEY) === "1";
    sessionStorage.setItem(VISITED_KEY, "1");
  } catch {
    // sessionStorage unavailable — treat as first visit.
  }

  // Loading any page other than /intro means the user has left the intro.
  if (path !== ROUTES.intro) revokeIntroPass();

  // First page of the session is /intro itself → allow it.
  if (path === ROUTES.intro && !hasVisited) setIntroPass(true);

  const redirect = path === ROUTES.home && (isReload || !hasVisited);
  // Grant the pass now (not in an effect) so it is in place before /intro mounts.
  if (redirect) setIntroPass(true);
  return redirect;
}

let shouldShowIntro = computeShouldShowIntro();

/** Returns true at most once per document load. */
export function consumeIntroRedirect(): boolean {
  const result = shouldShowIntro;
  shouldShowIntro = false;
  return result;
}
