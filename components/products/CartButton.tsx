"use client";

import Image from "next/image";
import { selectCartCount, selectCartTotal, useCartStore } from "@/lib/store/cartStore";
import { formatPrice } from "@/lib/utils/format";
import "./CartButton.css";

const MAX_BADGE_COUNT = 99;

// Cart icon with the number of units in a badge, and the cart total beside it. Only the icon
// while the cart is empty.
const CartButton = () => {
  const count = useCartStore(selectCartCount);
  const total = formatPrice(useCartStore(selectCartTotal));
  const isEmpty = count === 0;

  // TODO: open the checkout page on click once there is one.
  return (
    <button
      type="button"
      className="cart-button"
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
      {!isEmpty && <span className="cart-button--total">{total}</span>}
    </button>
  );
};

export default CartButton;
