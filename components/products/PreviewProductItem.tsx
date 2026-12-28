import Image from "next/image";
import Link from "next/link";
import type { Product } from "@/lib/types/categories";
import "./PreviewProductItem.css";

type PreviewProductItemProps = {
  product: Product;
  /** The product's own page; the whole card links to it. */
  href: string;
};

// Card size in the grid, so next/image serves a fitting file instead of a full-viewport one.
const IMAGE_SIZES = "(max-width: 640px) 100vw, (max-width: 1024px) 50vw, 25vw";

// Product preview card. The hover image is stacked on the main one and fades in with CSS,
// so this stays a Server Component (no client JS needed).
const PreviewProductItem = ({ product, href }: PreviewProductItemProps) => {
  const { name, mainImgUrl, hoverImgUrl } = product;

  return (
    <article className="preview-product--card">
      <Link href={href} className="preview-product--link">
        <div className="preview-product--media">
          {mainImgUrl ? (
            <Image
              src={mainImgUrl}
              alt={name}
              fill
              sizes={IMAGE_SIZES}
              className="preview-product--image preview-product--image-main"
            />
          ) : (
            <div className="preview-product--placeholder">No image</div>
          )}

          {/* Only when there's a second image; otherwise the main image just stays. */}
          {mainImgUrl && hoverImgUrl && (
            <Image
              src={hoverImgUrl}
              alt=""
              aria-hidden
              fill
              sizes={IMAGE_SIZES}
              className="preview-product--image preview-product--image-hover"
            />
          )}
        </div>

        <h2 className="preview-product--name">{name}</h2>
      </Link>
    </article>
  );
};

export default PreviewProductItem;
