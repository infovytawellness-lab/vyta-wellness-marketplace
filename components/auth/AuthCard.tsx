"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { motion, MotionConfig } from "framer-motion";
import { ROUTES } from "@/lib/constants/routes";
import SignInForm from "./SignInForm";
import SignUpForm from "./SignUpForm";
import "./Auth.css";

type AuthMode = "sign-in" | "sign-up";

const slide = { type: "tween", duration: 0.45, ease: [0.65, 0, 0.35, 1] } as const;

/**
 * Sign-in and sign-up forms side by side on one track, sliding to whichever the URL names.
 *
 * Rendered from a layout shared by /sign-in and /sign-up (both the full page and the modal),
 * so it stays mounted when switching between them and the slide can play. The mode comes from
 * the URL, which keeps browser back/forward and shared links in step with the visible form.
 */
const AuthCard = () => {
  const pathname = usePathname();
  const mode: AuthMode = pathname.startsWith(ROUTES.signUp) ? "sign-up" : "sign-in";
  const isSignUp = mode === "sign-up";

  return (
    // Turns the slides into instant swaps for people who ask their OS for reduced motion.
    <MotionConfig reducedMotion="user">
      <div className="auth-card">
        <nav className="auth-card--tabs" aria-label="Account">
          {/* `replace` so switching tabs doesn't stack history: one Back closes the modal. */}
          <Link
            href={ROUTES.signIn}
            replace
            scroll={false}
            className="auth-card--tab"
            aria-current={!isSignUp ? "page" : undefined}
          >
            Sign in
          </Link>
          <Link
            href={ROUTES.signUp}
            replace
            scroll={false}
            className="auth-card--tab"
            aria-current={isSignUp ? "page" : undefined}
          >
            Sign up
          </Link>
          <motion.span
            className="auth-card--tab-indicator"
            aria-hidden
            initial={false}
            animate={{ x: isSignUp ? "100%" : "0%" }}
            transition={slide}
          />
        </nav>

        <div className="auth-card--viewport">
          <motion.div
            className="auth-card--track"
            // initial={false}: open on the right form without sliding into place.
            initial={false}
            animate={{ x: isSignUp ? "-50%" : "0%" }}
            transition={slide}
          >
            {/* The hidden form is inert so Tab and screen readers skip it. */}
            <div className="auth-card--panel" inert={isSignUp}>
              <SignInForm />
            </div>
            <div className="auth-card--panel" inert={!isSignUp}>
              <SignUpForm />
            </div>
          </motion.div>
        </div>
      </div>
    </MotionConfig>
  );
};

export default AuthCard;
