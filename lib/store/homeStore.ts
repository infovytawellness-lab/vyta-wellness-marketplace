import { proxy } from "valtio";
import vytaProducts from "@/lib/data/vytaProducts.json";
import type { VytaProduct } from "@/lib/types/products";

/** The product shown on the home page.
 *  TODO: the data is a placeholder (made-up ids, price and points); request it from the API. */
const homeProduct: VytaProduct = vytaProducts[0];

const state = proxy({
    intro: true,
    // Color of the selected flavour, one of homeProduct.flavors.
    curBackdropColor: homeProduct.flavors[0].color,
  });

  export { homeProduct, state };