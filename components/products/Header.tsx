"use client";

import Image from "next/image";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { ROUTES } from "@/lib/constants/routes";
import { AiOutlineMenu, AiOutlineClose } from "react-icons/ai";
import { useSnapshot } from "valtio";
import { productsState } from "@/lib/store/productsStore";
import { useAuthStore, useIsSignedIn } from "@/lib/store/authStore";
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

  /** Removes "vyta-auth" from localStorage and goes to the home page. */
  const handleSignOut = () => {
    signOut();
    router.replace(ROUTES.home);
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
          <button type="button" className="header--sign-in" onClick={handleSignOut}>
            Sign out
          </button>
        ) : (
          // Opens as a modal over the current page (intercepted by app/products/@auth).
          <Link href={ROUTES.signIn} scroll={false} className="header--sign-in">
            Sign in
          </Link>
        )}
        <CartButton />
      </div>
    </header>
  );
};

export default Header;
