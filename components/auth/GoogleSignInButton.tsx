"use client";

import Script from "next/script";
import { useEffect, useRef, useState } from "react";
import { publicEnv } from "@/lib/config/env";

const GSI_SRC = "https://accounts.google.com/gsi/client";

/** Google draws its button between these widths, in pixels. */
const MIN_WIDTH = 200;
const MAX_WIDTH = 400;

/**
 * Google keeps one configuration per page, so it is set up once and its callback hands each
 * ID token to whichever button is on screen now (the full page or the modal).
 */
let initializedFor: string | null = null;
let deliverCredential: ((idToken: string) => void) | null = null;

interface GoogleSignInButtonProps {
  /** Gets Google's ID token after the user picks an account. Send it to the API. */
  onCredential: (idToken: string) => void;
  /** Wording on the button. */
  text?: "signin_with" | "signup_with" | "continue_with";
  disabled?: boolean;
}

/**
 * Google's own "Sign in with Google" button, drawn by Google Identity Services.
 * Renders nothing when NEXT_PUBLIC_GOOGLE_CLIENT_ID is blank.
 */
const GoogleSignInButton = ({
  onCredential,
  text = "signin_with",
  disabled = false,
}: GoogleSignInButtonProps) => {
  const clientId = publicEnv.googleClientId;
  const containerRef = useRef<HTMLDivElement>(null);
  const [isReady, setIsReady] = useState(false);
  const [loadFailed, setLoadFailed] = useState(false);

  // Always call the latest onCredential, without redrawing the button when it changes.
  const onCredentialRef = useRef(onCredential);
  useEffect(() => {
    onCredentialRef.current = onCredential;
  }, [onCredential]);

  // Disabled while a sign-in is in flight: ignore a second account pick.
  const disabledRef = useRef(disabled);
  useEffect(() => {
    disabledRef.current = disabled;
  }, [disabled]);

  useEffect(() => {
    const container = containerRef.current;
    const gsi = window.google?.accounts.id;
    if (!isReady || !container || !gsi || !clientId) return;

    const deliver = (idToken: string) => {
      if (!disabledRef.current) onCredentialRef.current(idToken);
    };
    deliverCredential = deliver;

    if (initializedFor !== clientId) {
      gsi.initialize({
        client_id: clientId,
        callback: ({ credential }) => deliverCredential?.(credential),
        context: "signin",
        ux_mode: "popup",
        itp_support: true,
      });
      initializedFor = clientId;
    }

    // Google's button has a fixed pixel width, so match the form's width and redraw on resize.
    let lastWidth = 0;
    const draw = () => {
      const width = Math.round(
        Math.min(MAX_WIDTH, Math.max(MIN_WIDTH, container.getBoundingClientRect().width)),
      );
      if (width === lastWidth) return;
      lastWidth = width;
      container.replaceChildren();
      gsi.renderButton(container, {
        type: "standard",
        theme: "filled_black",
        size: "large",
        text,
        shape: "rectangular",
        logo_alignment: "center",
        width,
      });
    };

    draw();
    const observer = new ResizeObserver(draw);
    observer.observe(container);

    return () => {
      observer.disconnect();
      // Only let go of our own handler: another button may have mounted since.
      if (deliverCredential === deliver) deliverCredential = null;
    };
  }, [isReady, clientId, text]);

  if (!clientId) return null;

  return (
    <>
      <Script
        src={GSI_SRC}
        strategy="afterInteractive"
        // onReady also runs when the script was already loaded, e.g. reopening the modal.
        onReady={() => setIsReady(true)}
        onError={() => setLoadFailed(true)}
      />
      {loadFailed ? (
        <p className="auth-form--hint" role="status">
          Google sign-in could not load. Check your connection or use your password.
        </p>
      ) : (
        <div
          ref={containerRef}
          className="auth-google"
          aria-busy={!isReady || disabled}
          data-disabled={disabled || undefined}
        />
      )}
    </>
  );
};

export default GoogleSignInButton;
