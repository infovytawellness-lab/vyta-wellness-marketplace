"use client";

import { useState } from "react";
import AddToCart from "@/components/products/AddToCart";
import ProductGallery from "@/components/products/ProductGallery";
import type { ProductDetails } from "@/lib/types/products";

type ProductDetailsViewProps = {
  product: ProductDetails;
};

// The gallery and the purchase card (styled in ./ProductPage.css). The selected flavor is kept
// here because both use it: picking one in the card changes the gallery images.
const ProductDetailsView = ({ product }: ProductDetailsViewProps) => {
  const [flavorId, setFlavorId] = useState(product.flavors[0]?.id);
  const flavor = product.flavors.find((item) => item.id === flavorId);

  return (
    <div className="product-page--layout">
      <ProductGallery images={flavor?.gallery ?? product.gallery ?? []} video={product.video} />
      <div className="product-page--purchase">
        <AddToCart product={product} flavorId={flavorId} onFlavorChange={setFlavorId} />
      </div>
    </div>
  );
};

export default ProductDetailsView;
