"use client";

import { useSyncExternalStore } from "react";
import Link from "next/link";
import { MdShoppingCart } from "react-icons/md";
import { ROUTES } from "@/lib/constants/routes";
import { cartItemKey, selectCartCount, useCartStore } from "@/lib/store/cartStore";
import CartItemCard from "./CartItemCard";
import CartSummary from "./CartSummary";
import "./Cart.css";

const subscribeToNothing = () => () => {};

/** False on the server and during hydration, when the saved cart isn't known yet. */
const useIsHydrated = () =>
  useSyncExternalStore(
    subscribeToNothing,
    () => true,
    () => false,
  );

// The cart page: the items on the left and the order summary on the right.
const CartView = () => {
  const isHydrated = useIsHydrated();
  const items = useCartStore((state) => state.items);
  const count = useCartStore(selectCartCount);

  return (
    <div className="cart">
      <div>
        <h1 className="cart--title">
          <MdShoppingCart size={24} aria-hidden />
          Shopping Cart
        </h1>
        {/* Blank until the saved cart is read, so a full cart never flashes "0 products". */}
        <p className="cart--count" aria-live="polite">
          {isHydrated && `${count} ${count === 1 ? "product" : "products"}`}
        </p>
      </div>

      {isHydrated && items.length === 0 && (
        <div className="cart--empty">
          <p>Your cart is empty.</p>
          <Link href={ROUTES.products} className="cart--primary">
            Browse products
          </Link>
        </div>
      )}

      {isHydrated && items.length > 0 && (
        <div className="cart--layout">
          <ul className="cart--items">
            {items.map((item) => (
              <CartItemCard key={cartItemKey(item)} item={item} />
            ))}
          </ul>
          <CartSummary />
        </div>
      )}
    </div>
  );
};

export default CartView;
