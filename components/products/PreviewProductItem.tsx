import Image from "next/image";
import type { Product } from "@/lib/types/categories";
import "./PreviewProductItem.css";

type PreviewProductItemProps = {
  product: Product;
};

// Card size in the grid, so next/image serves a fitting file instead of a full-viewport one.
const IMAGE_SIZES = "(max-width: 640px) 100vw, (max-width: 1024px) 50vw, 25vw";

// Product preview card. The hover image is stacked on the main one and fades in with CSS,
// so this stays a Server Component (no client JS needed).
const PreviewProductItem = ({ product }: PreviewProductItemProps) => {
  const { name, mainImgUrl, hoverImgUrl } = product;

  return (
    <article className="preview-product--card">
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
    </article>
  );
};

export default PreviewProductItem;
