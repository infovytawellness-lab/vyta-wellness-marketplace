"use client";

import Image from "next/image";
import Link from "next/link";
import { ROUTES } from "@/lib/constants/routes";
import {
  selectCartCount,
  selectCartCurrency,
  selectCartTotal,
  useCartStore,
} from "@/lib/store/cartStore";
import { formatAmount, formatPrice } from "@/lib/utils/format";
import "./CartButton.css";

type CartButtonProps = {
  /** "large" is a bigger icon with no hover background, for the home page. */
  size?: "default" | "large";
};

const MAX_BADGE_COUNT = 99;

// Cart icon with the number of units in a badge, and the cart total beside it. Only the icon
// while the cart is empty. Opens the cart page.
const CartButton = ({ size = "default" }: CartButtonProps) => {
  const count = useCartStore(selectCartCount);
  const amount = useCartStore(selectCartTotal);
  const currency = useCartStore(selectCartCurrency);
  const isEmpty = currency === undefined;
  const total = isEmpty ? "" : formatPrice(amount, currency);

  return (
    <Link
      href={ROUTES.cart}
      className={`cart-button ${size === "large" ? "cart-button-large" : ""}`}
      aria-label={
        isEmpty ? "Cart, empty" : `Cart, ${count} ${count === 1 ? "item" : "items"}, ${total}`
      }
    >
      <span className="cart-button--icon">
        <Image src="/svg/cart-logo.svg" alt="" width={24} height={22} />
        {!isEmpty && (
          <span className="cart-button--badge">
            {count > MAX_BADGE_COUNT ? `${MAX_BADGE_COUNT}+` : count}
          </span>
        )}
      </span>
      {!isEmpty && (
        <span className="cart-button--total">
          {currency === "AED" ? (
            <>
              <span className="cart-button--dirham" aria-hidden />
              {formatAmount(amount, currency)}
            </>
          ) : (
            total
          )}
        </span>
      )}
    </Link>
  );
};

export default CartButton;
