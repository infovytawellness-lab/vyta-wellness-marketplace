import { proxy } from "valtio";
import vytaProducts from "@/lib/data/vytaProducts.json";
import type { VytaProduct } from "@/lib/types/products";

import reactImg from "../../images/react.png";
import reactThumbImg from "../../images/react_thumb.png";
import threeImg from "../../images/three2.png";
import threeThumbImg from "../../images/three2_thumb.png";
import pmndrsImg from "../../images/pmndrs.png";
import pmndrsThumbImg from "../../images/pmndrs_thumb.png";

/** The product shown as the 3D bottle on the home page.
 *  TODO: the data is a placeholder (made-up ids, price and points); request it from the API. */
const homeProduct: VytaProduct = vytaProducts[0];

const state = proxy({
    intro: true,
    // Color of the selected flavour, one of homeProduct.flavors.
    curBackdropColor: homeProduct.flavors[0].color,
    // Incremented whenever a new flavour color is picked; the 3D model watches it to play its spin/fade animation.
    // A counter (not a boolean) so every click is a new value and React's useEffect always fires.
    spinTrigger: 0,
    decals: [
      { full: reactImg, thumb: reactThumbImg },
      { full: threeImg, thumb: threeThumbImg },
      { full: pmndrsImg, thumb: pmndrsThumbImg },
    ],
    color: "#EFBD4E",
    decal: threeImg,
  });

  export { homeProduct, state };