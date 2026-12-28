import type { Metadata } from "next";
import CartView from "@/components/cart/CartView";

export const metadata: Metadata = {
  title: "Shopping Cart | Vyta",
  description: "Review the products in your cart.",
};

// Under /products so it shares that layout: header, sidebar and the sign-in modal.
export default function CartPage() {
  return <CartView />;
}
