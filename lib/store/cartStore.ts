import { create } from "zustand";
import { createJSONStorage, persist } from "zustand/middleware";

export type CartItem = {
  productId: string;
  sizeId: string;
  /** Undefined when the product has no flavors. */
  flavorId?: string;
  /** Name, size, flavor and image as shown when it was added, so the cart page can list the
   *  item without requesting the product again. */
  name: string;
  sizeLabel: string;
  flavorName?: string;
  /** Undefined when the product has no images. */
  imgUrl?: string;
  /** Loyalty points earned for one unit. */
  unitPoints: number;
  /** Price of one unit in `currency`, as shown when it was added. */
  unitPrice: number;
  /** ISO 4217 code, e.g. "AED". */
  currency: string;
  quantity: number;
};

/** Most units of one item that can be picked at once. */
export const MAX_ITEM_QUANTITY = 99;

interface CartState {
  /** One entry per product, size and flavor combination. Kept in localStorage across reloads. */
  items: CartItem[];
  /** Adds the item, or raises the quantity if the same product, size and flavor is in the cart. */
  addItem: (item: CartItem) => void;
  /** Sets the quantity of an item already in the cart; 0 or less removes it. */
  setQuantity: (item: CartItem, quantity: number) => void;
}

/** Identifies a product, size and flavor combination, e.g. as a React key. */
export const cartItemKey = ({ productId, sizeId, flavorId }: CartItem) =>
  JSON.stringify([productId, sizeId, flavorId]);

const isSameItem = (a: CartItem, b: CartItem) =>
  cartItemKey(a) === cartItemKey(b);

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

      setQuantity: (item, quantity) =>
        set(({ items }) => ({
          items:
            quantity <= 0
              ? items.filter((other) => !isSameItem(other, item))
              : items.map((other) => (isSameItem(other, item) ? { ...other, quantity } : other)),
        })),
    }),
    {
      name: "vyta-cart",
      storage: createJSONStorage(() => localStorage),
      partialize: (state) => ({ items: state.items }),
      // Version 0 items had US dollar prices and no currency, and version 1 items had no name or
      // image to show on the cart page: start those carts empty.
      version: 2,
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
