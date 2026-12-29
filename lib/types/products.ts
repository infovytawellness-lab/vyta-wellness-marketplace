export type ProductImage = {
  url: string;
  alt: string;
};

export type ProductVideo = {
  url: string;
  /** Describes the video to screen readers. */
  label: string;
};

export type ProductSize = {
  id: string;
  label: string;
  /** In the product's `currency`. */
  price: number;
  /** Loyalty points earned for one unit. */
  points: number;
};

export type ProductFlavor = {
  id: string;
  name: string;
  /** Thumbnail in the flavor picker. */
  imgUrl: string;
  /** Gallery while this flavor is selected. The first image is the large one. An image that
   *  is the same for every flavor repeats its url in each. */
  gallery: ProductImage[];
};

/** Everything the product page shows for one product. */
export type ProductDetails = {
  /** Same id as the product's card in the category data. */
  id: string;
  name: string;
  inStock: boolean;
  /** ISO 4217 code for the size prices, e.g. "AED". */
  currency: string;
  /** At least one; the first is preselected. */
  sizes: ProductSize[];
  /** Can be empty for products without flavors. */
  flavors: ProductFlavor[];
  /** Only for products without flavors; otherwise each flavor has its own. */
  gallery?: ProductImage[];
  /** Promotional video (16:9), shown after the gallery images. */
  video?: ProductVideo;
};

export type VytaProductFlavor = {
  id: string;
  name: string;
  /** Hex color of the flavor's picker circle, the backdrop and the buttons. Unique per product. */
  color: string;
  /** Label texture for the 3D model. */
  textureUrl: string;
  /** Square product image of this flavor, e.g. on the cart page. */
  posterUrl: string;
};

/** A Vyta product shown as a 3D model. */
export type VytaProduct = Pick<ProductDetails, "id" | "name" | "inStock" | "currency" | "sizes"> & {
  /** GLB file, shared by every flavor. */
  modelUrl: string;
  /** At least one; the first is preselected. */
  flavors: VytaProductFlavor[];
};
