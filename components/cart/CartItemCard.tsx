import Image from "next/image";
import { AiOutlineMinus, AiOutlinePlus } from "react-icons/ai";
import { FaCrown } from "react-icons/fa";
import { MdDeleteOutline } from "react-icons/md";
import { MAX_ITEM_QUANTITY, useCartStore, type CartItem } from "@/lib/store/cartStore";
import { formatPrice } from "@/lib/utils/format";

type CartItemCardProps = {
  item: CartItem;
};

// One product in the cart. The left button removes the last unit, so it shows a bin at 1
// and a minus above that.
const CartItemCard = ({ item }: CartItemCardProps) => {
  const setQuantity = useCartStore((state) => state.setQuantity);
  const { name, sizeLabel, flavorName, imgUrl, quantity, currency } = item;
  const isLastUnit = quantity <= 1;

  return (
    <li className="cart-item">
      <div className="cart-item--media">
        {imgUrl && (
          <Image
            src={imgUrl}
            alt=""
            fill
            sizes="(max-width: 640px) 128px, 196px"
            className="cart-item--image"
          />
        )}
        <span className="cart-item--points" title="Points earned">
          +{item.unitPoints * quantity}
          <FaCrown size={14} aria-hidden />
          <span className="sr-only"> points</span>
        </span>
      </div>

      <div className="cart-item--body">
        <div>
          <h2 className="cart-item--name">
            {name} {sizeLabel}
          </h2>
          {flavorName && (
            <p className="cart-item--flavor">
              Flavor: <span>{flavorName}</span>
            </p>
          )}
        </div>

        <div className="cart-item--footer">
          <div className="cart-item--quantity" role="group" aria-label={`Quantity of ${name}`}>
            <button
              type="button"
              className="cart-item--step"
              onClick={() => setQuantity(item, quantity - 1)}
              aria-label={isLastUnit ? `Remove ${name} from cart` : "Decrease quantity"}
            >
              {isLastUnit ? (
                <MdDeleteOutline size={16} aria-hidden />
              ) : (
                <AiOutlineMinus size={14} aria-hidden />
              )}
            </button>
            <span className="cart-item--count" aria-live="polite">
              {quantity}
            </span>
            <button
              type="button"
              className="cart-item--step"
              onClick={() => setQuantity(item, quantity + 1)}
              disabled={quantity >= MAX_ITEM_QUANTITY}
              aria-label="Increase quantity"
            >
              <AiOutlinePlus size={14} aria-hidden />
            </button>
          </div>
          <span className="cart-item--price">{formatPrice(item.unitPrice * quantity, currency)}</span>
        </div>
      </div>
    </li>
  );
};

export default CartItemCard;
