import { proxy } from "valtio";

import reactImg from "../../images/react.png";
import reactThumbImg from "../../images/react_thumb.png";
import threeImg from "../../images/three2.png";
import threeThumbImg from "../../images/three2_thumb.png";
import pmndrsImg from "../../images/pmndrs.png";
import pmndrsThumbImg from "../../images/pmndrs_thumb.png";

const state = proxy({
    intro: true,
    colors: ["#dd936c", "#9eb65b", "#fa747a"],
    vitaProductUrl: '/models/LargeBottle_Peach.glb',
    vitaProductTextures: ['/textures/LargeBottle_Color_Peach.png', '/textures/LargeBottle_Color_GreenApple.png', '/textures/LargeBottle_Color_Watermelon.png'],
    curBackdropColor: "#dd936c",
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

  export { state };