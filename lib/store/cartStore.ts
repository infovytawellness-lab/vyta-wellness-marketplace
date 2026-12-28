import { create } from "zustand";
import { createJSONStorage, persist } from "zustand/middleware";

export type CartItem = {
  productId: string;
  sizeId: string;
  /** Undefined when the product has no flavors. */
  flavorId?: string;
  /** Price of one unit in `currency`, as shown when it was added. */
  unitPrice: number;
  /** ISO 4217 code, e.g. "AED". */
  currency: string;
  quantity: number;
};

interface CartState {
  /** One entry per product, size and flavor combination. Kept in localStorage across reloads. */
  items: CartItem[];
  /** Adds the item, or raises the quantity if the same product, size and flavor is in the cart. */
  addItem: (item: CartItem) => void;
}

const isSameItem = (a: CartItem, b: CartItem) =>
  a.productId === b.productId && a.sizeId === b.sizeId && a.flavorId === b.flavorId;

/** Renders empty on the server and during hydration, then the saved cart, with no mismatch. */
export const useCartStore = create<CartState>()(
  persist(
    (set) => ({
      items: [],

      addItem: (item) =>
        set(({ items }) => {
          const existing = items.find((other) => isSameItem(other, item));
          if (!existing) return { items: [...items, item] };

          // The latest price wins if it changed since the item was first added.
          const updated = { ...item, quantity: existing.quantity + item.quantity };
          return { items: items.map((other) => (other === existing ? updated : other)) };
        }),
    }),
    {
      name: "vyta-cart",
      storage: createJSONStorage(() => localStorage),
      partialize: (state) => ({ items: state.items }),
      // Version 0 items had US dollar prices and no currency: start those carts empty.
      version: 1,
      migrate: () => ({ items: [] }),
    },
  ),
);

/** Number of units in the cart. */
export const selectCartCount = (state: CartState) =>
  state.items.reduce((count, item) => count + item.quantity, 0);

/** Currency of the cart, undefined while it is empty. Assumes every product uses the same one. */
export const selectCartCurrency = (state: CartState) => state.items[0]?.currency;

/** Cart total, in the currency from `selectCartCurrency`. */
export const selectCartTotal = (state: CartState) =>
  state.items.reduce((total, item) => total + item.unitPrice * item.quantity, 0);
