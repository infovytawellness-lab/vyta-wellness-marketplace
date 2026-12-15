"use client";

import { useEffect, useSyncExternalStore } from "react";
import { useRouter } from "next/navigation";
import { isSignedIn } from "@/lib/store/authStore";
import { ROUTES } from "@/lib/constants/routes";

const noopSubscribe = () => () => {};

/**
 * Wraps /sign-in and /sign-up. A signed-in user (a "vyta-auth" session with an access token)
 * never sees them: the full page sends them home, the modal closes onto the page under it.
 *
 * Checked once, on arrival. Signing in on these routes is not a reason to redirect here:
 * the forms already leave on success, and a second navigation would undo theirs.
 */
export function GuestOnlyGuard({
  children,
  inModal = false,
}: {
  children: React.ReactNode;
  inModal?: boolean;
}) {
  const router = useRouter();
  // Server snapshot is "signed in", so nothing renders until the client has checked.
  const blocked = useSyncExternalStore(noopSubscribe, isSignedIn, () => true);

  useEffect(() => {
    if (!isSignedIn()) return;
    if (inModal) router.back();
    else router.replace(ROUTES.home);
    // On arrival only: see the note above.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  return blocked ? null : children;
}
