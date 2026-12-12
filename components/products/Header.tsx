"use client";

import Image from "next/image";
import { AiOutlineMenu, AiOutlineClose } from "react-icons/ai";
import { useSnapshot } from "valtio";
import { productsState } from "@/lib/store/productsStore";
import "./Header.css";

const Header = () => {
  const snap = useSnapshot(productsState);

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
      <div className="header--logo">
        <Image src="/svg/vita-logo.svg" alt="Vyta logo" width={120} height={40} priority />
      </div>
    </header>
  );
};

export default Header;
