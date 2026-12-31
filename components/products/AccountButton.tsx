"use client";

import Image from "next/image";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { ROUTES, isProtectedRoute } from "@/lib/constants/routes";
import { useAuthStore, useIsSignedIn } from "@/lib/store/authStore";
import AccountMenu from "./AccountMenu";
import "./AccountButton.css";

type AccountButtonProps = {
  /** "large" is the home page version: bigger, with its own icon and no hover background. */
  size?: "default" | "large";
};

// Account icon. Signed out, it links to sign-in; signed in, it opens a menu (AccountMenu).
const AccountButton = ({ size = "default" }: AccountButtonProps) => {
  const router = useRouter();
  const isSignedIn = useIsSignedIn();
  const signOut = useAuthStore((state) => state.signOut);

  /** Removes "vyta-auth" from localStorage. Stays on the page, unless it is a protected one. */
  const handleSignOut = () => {
    signOut();
    if (isProtectedRoute(window.location.pathname)) router.replace(ROUTES.home);
  };

  const icon =
    size === "large" ? (
      <Image src="/svg/account-logo-home.svg" alt="" width={40} height={40} />
    ) : (
      <Image src="/svg/account-logo.svg" alt="" width={24} height={24} />
    );

  return (
    <div className={size === "large" ? "account-large" : undefined}>
      {isSignedIn ? (
        <AccountMenu icon={icon} onSignOut={handleSignOut} />
      ) : (
        // Opens as a modal over the current page (intercepted by app/products/@auth and
        // app/(home)/home/@auth).
        <Link
          href={ROUTES.signIn}
          scroll={false}
          className="account-button"
          aria-label="Sign in or sign up"
          title="Sign in or sign up"
        >
          {icon}
        </Link>
      )}
    </div>
  );
};

export default AccountButton;
