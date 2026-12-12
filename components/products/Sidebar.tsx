"use client";

import { motion, AnimatePresence } from "framer-motion";
import { useSnapshot } from "valtio";
import { productsState } from "@/lib/store/productsStore";
import "./Sidebar.css";

const Sidebar = () => {
  const snap = useSnapshot(productsState);

  return (
    <AnimatePresence>
      {snap.sidebarOpen && (
        <motion.aside
          id="products-sidebar"
          className="sidebar--container"
          // Slides in from the left edge, and back out to the left when closed.
          initial={{ x: "-100%" }}
          animate={{ x: 0 }}
          exit={{ x: "-100%" }}
          transition={{ type: "tween", duration: 0.35, ease: "easeInOut" }}
        ></motion.aside>
      )}
    </AnimatePresence>
  );
};

export default Sidebar;
