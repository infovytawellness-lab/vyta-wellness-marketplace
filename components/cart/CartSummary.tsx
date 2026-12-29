import { selectCartCurrency, selectCartTotal, useCartStore } from "@/lib/store/cartStore";
import { formatPrice } from "@/lib/utils/format";

// Order totals with the checkout button under them. Only for a cart with items.
const CartSummary = () => {
  const amount = useCartStore(selectCartTotal);
  const currency = useCartStore(selectCartCurrency);
  if (currency === undefined) return null;

  const subtotal = formatPrice(amount, currency);

  return (
    <div className="cart-summary">
      <div className="cart-summary--card">
        <h2 className="cart-summary--title">Summary</h2>
        <dl>
          <div className="cart-summary--row">
            <dt>Subtotal</dt>
            <dd>{subtotal}</dd>
          </div>
          {/* TODO: show the shipping cost, and add it to the total, once the API returns one. */}
          <div className="cart-summary--row">
            <dt>Shipping</dt>
            <dd className="cart-summary--pending">Calculated at checkout</dd>
          </div>
          <div className="cart-summary--row cart-summary--total">
            <dt>Total</dt>
            <dd>{subtotal}</dd>
          </div>
        </dl>
      </div>

      {/* TODO: open the checkout page on click once there is one. */}
      <button type="button" className="cart--primary">
        Proceed to checkout
      </button>
    </div>
  );
};

export default CartSummary;
