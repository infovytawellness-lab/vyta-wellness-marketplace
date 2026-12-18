"use client";

import { createContext, useContext, useEffect, type ReactNode } from "react";
import { useRouter } from "next/navigation";
import { motion } from "framer-motion";
import { AiOutlineClose } from "react-icons/ai";
import "./Auth.css";

const InAuthModalContext = createContext(false);

/** True inside the modal, false on the full /sign-in and /sign-up pages. */
export const useIsInAuthModal = () => useContext(InAuthModalContext);

/**
 * Overlay shell for the intercepted /sign-in and /sign-up routes.
 *
 * Closing goes back in history, which drops the intercepted URL and returns the
 * slot to its default (empty) state, so the page underneath is shown again.
 */
const AuthModal = ({ children }: { children: ReactNode }) => {
  const router = useRouter();

  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === "Escape") router.back();
    };
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [router]);

  return (
    <motion.div
      className="auth-modal--backdrop"
      initial={{ opacity: 0 }}
      animate={{ opacity: 1 }}
      transition={{ duration: 0.2 }}
      // Only a click on the backdrop itself closes, not one inside the dialog.
      onClick={(event) => {
        if (event.target === event.currentTarget) router.back();
      }}
    >
      <motion.div
        role="dialog"
        aria-modal="true"
        aria-label="Sign in or create an account"
        className="auth-modal--dialog"
        initial={{ opacity: 0, y: 24, scale: 0.97 }}
        animate={{ opacity: 1, y: 0, scale: 1 }}
        transition={{ type: "tween", duration: 0.3, ease: "easeOut" }}
      >
        <button
          type="button"
          className="auth-modal--close"
          onClick={() => router.back()}
          aria-label="Close"
        >
          <AiOutlineClose size={20} />
        </button>
        <InAuthModalContext.Provider value={true}>{children}</InAuthModalContext.Provider>
      </motion.div>
    </motion.div>
  );
};

export default AuthModal;
