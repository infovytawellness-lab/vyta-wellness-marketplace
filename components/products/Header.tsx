"use client";

import Image from "next/image";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { ROUTES, isProtectedRoute } from "@/lib/constants/routes";
import { AiOutlineMenu, AiOutlineClose } from "react-icons/ai";
import { useSnapshot } from "valtio";
import { productsState } from "@/lib/store/productsStore";
import { useAuthStore, useIsSignedIn } from "@/lib/store/authStore";
import AccountMenu from "./AccountMenu";
import CartButton from "./CartButton";
import "./Header.css";

const Header = () => {
  const snap = useSnapshot(productsState);
  const router = useRouter();

  const isSignedIn = useIsSignedIn();
  const signOut = useAuthStore((state) => state.signOut);

  const handleLogo = () => {
    router.push(ROUTES.home);
  };

  /** Removes "vyta-auth" from localStorage. Stays on the page, unless it is a protected one. */
  const handleSignOut = () => {
    signOut();
    if (isProtectedRoute(window.location.pathname)) router.replace(ROUTES.home);
  };

  return (
    <header className="header--container">
      <button
        type="button"
        className="header--menu-button"
        onClick={() => (productsState.sidebarOpen = !productsState.sidebarOpen)}
        aria-label={snap.sidebarOpen ? "Close menu" : "Open menu"}
        aria-expanded={snap.sidebarOpen}
        aria-controls="products-sidebar"
      >
        {snap.sidebarOpen ? <AiOutlineClose size={26} /> : <AiOutlineMenu size={26} />}
      </button>
      <button type="button" className="header--logo" onClick={handleLogo}>
        <Image src="/svg/vita-logo.svg" alt="Vyta logo" width={120} height={40} priority />
      </button>
      <div className="header--actions">
        {isSignedIn ? (
          <AccountMenu onSignOut={handleSignOut} />
        ) : (
          // Opens as a modal over the current page (intercepted by app/products/@auth).
          <Link
            href={ROUTES.signIn}
            scroll={false}
            className="header--account"
            aria-label="Sign in or sign up"
            title="Sign in or sign up"
          >
            <Image src="/svg/account-logo.svg" alt="" width={24} height={24} />
          </Link>
        )}
        <CartButton />
      </div>
    </header>
  );
};

export default Header;
