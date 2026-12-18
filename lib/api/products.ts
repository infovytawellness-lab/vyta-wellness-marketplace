import { productDetails } from "@/lib/data/productDetails";
import type { ProductDetails } from "@/lib/types/products";

/**
 * Details for one product, or undefined when there are none.
 *
 * TODO: request these from the API by productId (apiRequest in ./client). It's async already,
 * so the product page won't need to change how it calls this.
 */
export const getProductDetails = async (productId: string): Promise<ProductDetails | undefined> =>
  productDetails.find((product) => product.id === productId);
