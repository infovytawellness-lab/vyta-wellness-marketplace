"use client";

import Image from "next/image";
import { useRouter } from "next/navigation";
import { ROUTES } from "@/lib/constants/routes";
import { AiOutlineMenu, AiOutlineClose } from "react-icons/ai";
import { useSnapshot } from "valtio";
import { productsState } from "@/lib/store/productsStore";
import AccountButton from "./AccountButton";
import CartButton from "./CartButton";
import "./Header.css";

const Header = () => {
  const snap = useSnapshot(productsState);
  const router = useRouter();

  const handleLogo = () => {
    router.push(ROUTES.home);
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
        <AccountButton />
        <CartButton />
      </div>
    </header>
  );
};

export default Header;
