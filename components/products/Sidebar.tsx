"use client";

import Link from "next/link";
import { motion, AnimatePresence } from "framer-motion";
import { useSnapshot } from "valtio";
import { AiOutlineRight } from "react-icons/ai";
import { productsState } from "@/lib/store/productsStore";
import "./Sidebar.css";

type SidebarProps = {
  categories: { id: string; name: string; subCategories: { id: string; name: string }[] }[];
};

// Closing the sidebar while the link navigates; the slide-out animation plays as the new page loads.
const closeSidebar = () => {
  productsState.sidebarOpen = false;
};

const Sidebar = ({ categories }: SidebarProps) => {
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
        >
          <nav aria-label="Product categories">
            <ul className="sidebar--sections">
              {categories.map((category) => {
                // Categories without sub items (e.g. "Doping-Free Certified") get no arrow and no panel.
                const hasSubCategories = category.subCategories.length > 0;

                return (
                  // One section per main category. Hovering it (or tabbing into it) opens its sub panel.
                  <li key={category.id} className="sidebar--section">
                    <Link
                      href={`/products/${category.id}`}
                      className="sidebar--section-link"
                      onClick={closeSidebar}
                    >
                      <span>{category.name}</span>
                      {hasSubCategories && <AiOutlineRight size={14} aria-hidden />}
                    </Link>

                    {hasSubCategories && (
                      <ul className="sidebar--subpanel" aria-label={category.name}>
                        {category.subCategories.map((subCategory) => (
                          <li key={subCategory.id}>
                            <Link
                              href={`/products/${category.id}/${subCategory.id}`}
                              className="sidebar--subitem-link"
                              onClick={closeSidebar}
                            >
                              {subCategory.name}
                            </Link>
                          </li>
                        ))}
                      </ul>
                    )}
                  </li>
                );
              })}
            </ul>
          </nav>
        </motion.aside>
      )}
    </AnimatePresence>
  );
};

export default Sidebar;
