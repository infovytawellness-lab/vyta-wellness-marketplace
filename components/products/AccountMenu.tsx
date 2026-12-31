"use client";

import { useEffect, useId, useRef, useState, type FocusEvent } from "react";
import Image from "next/image";
import Link from "next/link";
import { ROUTES } from "@/lib/constants/routes";
import "./AccountMenu.css";

type AccountMenuProps = {
  onSignOut: () => void;
};

// Account icon of a signed-in user, with a small dropdown: Profile and Sign out. Closes on
// Escape, on a click outside, and when keyboard focus leaves it.
const AccountMenu = ({ onSignOut }: AccountMenuProps) => {
  const [isOpen, setIsOpen] = useState(false);
  const rootRef = useRef<HTMLDivElement>(null);
  const triggerRef = useRef<HTMLButtonElement>(null);
  const panelId = useId();

  useEffect(() => {
    if (!isOpen) return;

    const handlePointerDown = (event: PointerEvent) => {
      if (!rootRef.current?.contains(event.target as Node)) setIsOpen(false);
    };
    const handleKeyDown = (event: KeyboardEvent) => {
      if (event.key !== "Escape") return;
      setIsOpen(false);
      triggerRef.current?.focus();
    };

    document.addEventListener("pointerdown", handlePointerDown);
    document.addEventListener("keydown", handleKeyDown);
    return () => {
      document.removeEventListener("pointerdown", handlePointerDown);
      document.removeEventListener("keydown", handleKeyDown);
    };
  }, [isOpen]);

  const handleBlur = (event: FocusEvent<HTMLDivElement>) => {
    // No relatedTarget: focus went nowhere (Safari doesn't focus clicked buttons), so stay open.
    if (event.relatedTarget && !event.currentTarget.contains(event.relatedTarget)) {
      setIsOpen(false);
    }
  };

  return (
    <div ref={rootRef} className="account-menu" onBlur={handleBlur}>
      <button
        ref={triggerRef}
        type="button"
        className="header--account"
        onClick={() => setIsOpen(!isOpen)}
        aria-label="Account, signed in"
        title="Account"
        aria-expanded={isOpen}
        aria-controls={panelId}
      >
        <span className="account-menu--icon">
          <Image src="/svg/account-logo.svg" alt="" width={24} height={24} />
        </span>
      </button>

      {isOpen && (
        <ul id={panelId} className="account-menu--panel">
          <li>
            <Link
              href={ROUTES.profile}
              className="account-menu--item"
              onClick={() => setIsOpen(false)}
            >
              <Image src="/svg/account-logo.svg" alt="" width={18} height={18} />
              Profile
            </Link>
          </li>
          <li>
            <button type="button" className="account-menu--item" onClick={onSignOut}>
              <Image src="/svg/sign-out-logo.svg" alt="" width={18} height={18} />
              Sign out
            </button>
          </li>
        </ul>
      )}
    </div>
  );
};

export default AccountMenu;
