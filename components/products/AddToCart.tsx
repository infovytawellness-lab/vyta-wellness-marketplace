"use client";

import { useEffect, useId, useRef, useState } from "react";
import Image from "next/image";
import {
  AiFillHeart,
  AiOutlineCheck,
  AiOutlineDown,
  AiOutlineHeart,
  AiOutlineLeft,
  AiOutlineLink,
  AiOutlineMinus,
  AiOutlinePlus,
  AiOutlineRight,
} from "react-icons/ai";
import { FaCrown } from "react-icons/fa";
import { MAX_ITEM_QUANTITY, useCartStore } from "@/lib/store/cartStore";
import type { ProductDetails } from "@/lib/types/products";
import { formatPrice } from "@/lib/utils/format";
import DragScrollList from "./DragScrollList";
import "./AddToCart.css";

type AddToCartProps = {
  product: ProductDetails;
  /** Undefined when the product has no flavors. */
  flavorId: string | undefined;
  onFlavorChange: (flavorId: string) => void;
};

// How long the "link copied" tick stays.
const COPIED_MS = 2000;

// Purchase card for a product page: price, size, quantity and flavor, with the
// "Add to Cart" button under it.
const AddToCart = ({ product, flavorId, onFlavorChange }: AddToCartProps) => {
  const { name, currency, sizes, flavors, inStock } = product;
  const addItem = useCartStore((state) => state.addItem);

  const [sizeId, setSizeId] = useState(sizes[0].id);
  const [quantity, setQuantity] = useState(1);
  const [isFavorite, setIsFavorite] = useState(false);
  const [isCopied, setIsCopied] = useState(false);

  const flavorLabelId = useId();
  const flavorListRef = useRef<HTMLUListElement>(null);

  const size = sizes.find((item) => item.id === sizeId) ?? sizes[0];

  useEffect(() => {
    if (!isCopied) return;
    const timer = setTimeout(() => setIsCopied(false), COPIED_MS);
    return () => clearTimeout(timer);
  }, [isCopied]);

  const handleCopyLink = async () => {
    try {
      await navigator.clipboard.writeText(window.location.href);
      setIsCopied(true);
    } catch {
      // No clipboard access (blocked, or the page isn't on https/localhost): show the link to copy.
      window.prompt("Copy this link", window.location.href);
    }
  };

  // One "page" of flavors left (-1) or right (1).
  const scrollFlavors = (direction: -1 | 1) => {
    const list = flavorListRef.current;
    list?.scrollBy({ left: direction * list.clientWidth * 0.75, behavior: "smooth" });
  };

  const handleAddToCart = () => {
    const flavor = flavors.find((item) => item.id === flavorId);
    addItem({
      productId: product.id,
      sizeId: size.id,
      flavorId,
      name,
      sizeLabel: size.label,
      flavorName: flavor?.name,
      imgUrl: (flavor?.gallery ?? product.gallery)?.[0]?.url,
      unitPoints: size.points,
      unitPrice: size.price,
      currency,
      quantity,
    });
  };

  return (
    <div className="add-to-cart">
      <div className="add-to-cart--card">
        <div className="add-to-cart--heading">
          <h1 className="add-to-cart--name">
            {name} {size.label}
          </h1>
          <button
            type="button"
            className="add-to-cart--icon-button"
            onClick={handleCopyLink}
            aria-label={isCopied ? "Link copied" : "Copy link"}
          >
            {isCopied ? <AiOutlineCheck size={16} /> : <AiOutlineLink size={16} />}
          </button>
          <button
            type="button"
            className="add-to-cart--icon-button"
            onClick={() => setIsFavorite(!isFavorite)}
            aria-label="Favorite"
            aria-pressed={isFavorite}
          >
            {isFavorite ? <AiFillHeart size={16} /> : <AiOutlineHeart size={16} />}
          </button>
        </div>

        <div className="add-to-cart--summary">
          <span className="add-to-cart--price">{formatPrice(size.price, currency)}</span>
          <span className="add-to-cart--points" title="Points earned">
            <FaCrown size={13} aria-hidden />
            {size.points}
            <span className="sr-only"> points</span>
          </span>
          <span className="add-to-cart--stock">{inStock ? "In stock" : "Out of stock"}</span>
        </div>

        <div className="add-to-cart--options">
          <div className="add-to-cart--size">
            <select
              className="add-to-cart--select"
              value={size.id}
              onChange={(event) => setSizeId(event.target.value)}
              aria-label="Size"
            >
              {sizes.map((item) => (
                <option key={item.id} value={item.id}>
                  {item.label}
                </option>
              ))}
            </select>
            <AiOutlineDown size={12} aria-hidden />
          </div>

          <div className="add-to-cart--quantity" role="group" aria-label="Quantity">
            <button
              type="button"
              className="add-to-cart--step"
              onClick={() => setQuantity(quantity - 1)}
              disabled={quantity <= 1}
              aria-label="Decrease quantity"
            >
              <AiOutlineMinus size={12} aria-hidden />
            </button>
            <span className="add-to-cart--count" aria-live="polite">
              {quantity}
            </span>
            <button
              type="button"
              className="add-to-cart--step"
              onClick={() => setQuantity(quantity + 1)}
              disabled={quantity >= MAX_ITEM_QUANTITY}
              aria-label="Increase quantity"
            >
              <AiOutlinePlus size={12} aria-hidden />
            </button>
          </div>
        </div>

        {flavors.length > 0 && (
          <div role="group" aria-labelledby={flavorLabelId}>
            <p id={flavorLabelId} className="add-to-cart--label">
              Flavor
            </p>
            <div className="add-to-cart--flavors">
              <DragScrollList ref={flavorListRef} className="add-to-cart--flavor-list">
                {flavors.map((flavor) => (
                  <li key={flavor.id}>
                    <button
                      type="button"
                      className="add-to-cart--flavor"
                      onClick={() => onFlavorChange(flavor.id)}
                      aria-pressed={flavor.id === flavorId}
                    >
                      <Image
                        src={flavor.imgUrl}
                        alt=""
                        width={84}
                        height={84}
                        className="add-to-cart--flavor-image"
                      />
                      <span>{flavor.name}</span>
                    </button>
                  </li>
                ))}
              </DragScrollList>

              <button
                type="button"
                className="add-to-cart--arrow add-to-cart--arrow-left"
                onClick={() => scrollFlavors(-1)}
                aria-label="Previous flavors"
              >
                <AiOutlineLeft size={12} aria-hidden />
              </button>
              <button
                type="button"
                className="add-to-cart--arrow add-to-cart--arrow-right"
                onClick={() => scrollFlavors(1)}
                aria-label="More flavors"
              >
                <AiOutlineRight size={12} aria-hidden />
              </button>
            </div>
          </div>
        )}
      </div>

      <button
        type="button"
        className="add-to-cart--submit"
        onClick={handleAddToCart}
        disabled={!inStock}
      >
        {inStock ? "Add to Cart" : "Out of stock"}
      </button>
    </div>
  );
};

export default AddToCart;
