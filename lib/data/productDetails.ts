import type { ProductDetails } from "@/lib/types/products";

/** Placeholder product page data, one entry per product, each shaped like the server's future
 *  response for that productId. Read it through getProductDetails() in lib/api/products.ts. */
export const productDetails: ProductDetails[] = [
  {
    id: "real-whay",
    name: "Real Whay",
    currency: "AED",
    inStock: true,
    sizes: [
      { id: "907g", label: "907 g", price: 24000, points: 275 },
      { id: "2000g", label: "2000 g", price: 46000, points: 540 },
    ],
    flavors: [
      {
        id: "unflavored",
        name: "Unflavored",
        imgUrl: "/product-images/dummy/flavors/unflavored.webp",
        gallery: [
          {
            url: "/product-images/dummy/real-whay/unflavored/gallery-1.webp",
            alt: "Real Whay Unflavored pouch and shaker bottle",
          },
          {
            url: "/product-images/dummy/real-whay/unflavored/gallery-2.webp",
            alt: "Real Whay Unflavored shake splashing out of a jar",
          },
          { url: "/product-images/dummy/real-whay/gallery-3.webp", alt: "Real Whay key benefits" },
          {
            url: "/product-images/dummy/real-whay/unflavored/gallery-4.webp",
            alt: "Real Whay Unflavored protein, sugars and fat per 100 g",
          },
        ],
      },
      {
        id: "banana",
        name: "Banana",
        imgUrl: "/product-images/dummy/flavors/banana.webp",
        gallery: [
          {
            url: "/product-images/dummy/real-whay/banana/gallery-1.webp",
            alt: "Real Whay Banana pouch and shaker bottle",
          },
          {
            url: "/product-images/dummy/real-whay/banana/gallery-2.webp",
            alt: "Real Whay Banana shake splashing out of a jar",
          },
          { url: "/product-images/dummy/real-whay/gallery-3.webp", alt: "Real Whay key benefits" },
          {
            url: "/product-images/dummy/real-whay/banana/gallery-4.webp",
            alt: "Real Whay Banana protein, sugars and fat per 100 g",
          },
        ],
      },
      {
        id: "belgian-chocolate",
        name: "Belgian Chocolate",
        imgUrl: "/product-images/dummy/flavors/belgian-chocolate.webp",
        gallery: [
          {
            url: "/product-images/dummy/real-whay/belgian-chocolate/gallery-1.webp",
            alt: "Real Whay Belgian Chocolate pouch and shaker bottle",
          },
          {
            url: "/product-images/dummy/real-whay/belgian-chocolate/gallery-2.webp",
            alt: "Real Whay Belgian Chocolate shake splashing out of a jar",
          },
          { url: "/product-images/dummy/real-whay/gallery-3.webp", alt: "Real Whay key benefits" },
          {
            url: "/product-images/dummy/real-whay/belgian-chocolate/gallery-4.webp",
            alt: "Real Whay Belgian Chocolate protein, sugars and fat per 100 g",
          },
        ],
      },
      {
        id: "chocolate",
        name: "Chocolate",
        imgUrl: "/product-images/dummy/flavors/chocolate.webp",
        gallery: [
          {
            url: "/product-images/dummy/real-whay/chocolate/gallery-1.webp",
            alt: "Real Whay Chocolate pouch and shaker bottle",
          },
          {
            url: "/product-images/dummy/real-whay/chocolate/gallery-2.webp",
            alt: "Real Whay Chocolate shake splashing out of a jar",
          },
          { url: "/product-images/dummy/real-whay/gallery-3.webp", alt: "Real Whay key benefits" },
          {
            url: "/product-images/dummy/real-whay/chocolate/gallery-4.webp",
            alt: "Real Whay Chocolate protein, sugars and fat per 100 g",
          },
        ],
      },
      {
        id: "cookies-and-cream",
        name: "Cookies & Cream",
        imgUrl: "/product-images/dummy/flavors/cookies-and-cream.webp",
        gallery: [
          {
            url: "/product-images/dummy/real-whay/cookies-and-cream/gallery-1.webp",
            alt: "Real Whay Cookies & Cream pouch and shaker bottle",
          },
          {
            url: "/product-images/dummy/real-whay/cookies-and-cream/gallery-2.webp",
            alt: "Real Whay Cookies & Cream shake splashing out of a jar",
          },
          { url: "/product-images/dummy/real-whay/gallery-3.webp", alt: "Real Whay key benefits" },
          {
            url: "/product-images/dummy/real-whay/cookies-and-cream/gallery-4.webp",
            alt: "Real Whay Cookies & Cream protein, sugars and fat per 100 g",
          },
        ],
      },
      {
        id: "strawberry",
        name: "Strawberry",
        imgUrl: "/product-images/dummy/flavors/strawberry.webp",
        gallery: [
          {
            url: "/product-images/dummy/real-whay/strawberry/gallery-1.webp",
            alt: "Real Whay Strawberry pouch and shaker bottle",
          },
          {
            url: "/product-images/dummy/real-whay/strawberry/gallery-2.webp",
            alt: "Real Whay Strawberry shake splashing out of a jar",
          },
          { url: "/product-images/dummy/real-whay/gallery-3.webp", alt: "Real Whay key benefits" },
          {
            url: "/product-images/dummy/real-whay/strawberry/gallery-4.webp",
            alt: "Real Whay Strawberry protein, sugars and fat per 100 g",
          },
        ],
      },
      {
        id: "vanilla",
        name: "Vanilla",
        imgUrl: "/product-images/dummy/flavors/vanilla.webp",
        gallery: [
          {
            url: "/product-images/dummy/real-whay/vanilla/gallery-1.webp",
            alt: "Real Whay Vanilla pouch and shaker bottle",
          },
          {
            url: "/product-images/dummy/real-whay/vanilla/gallery-2.webp",
            alt: "Real Whay Vanilla shake splashing out of a jar",
          },
          { url: "/product-images/dummy/real-whay/gallery-3.webp", alt: "Real Whay key benefits" },
          {
            url: "/product-images/dummy/real-whay/vanilla/gallery-4.webp",
            alt: "Real Whay Vanilla protein, sugars and fat per 100 g",
          },
        ],
      },
    ],
    video: {
      url: "/product-videos/dummy/real-whay/promo.mp4",
      label: "Real Whay promotional video",
    },
  },
  {
    id: "supreme-whay",
    name: "Supreme Whay",
    currency: "AED",
    inStock: true,
    sizes: [
      { id: "907g", label: "907 g", price: 20000, points: 310 },
      { id: "2000g", label: "2000 g", price: 38000, points: 595 },
    ],
    flavors: [
      {
        id: "unflavored",
        name: "Unflavored",
        imgUrl: "/product-images/dummy/flavors/unflavored.webp",
        gallery: [
          {
            url: "/product-images/dummy/supreme-whay/unflavored/gallery-1.webp",
            alt: "Supreme Whay Unflavored pouch and shaker bottle",
          },
          {
            url: "/product-images/dummy/supreme-whay/unflavored/gallery-2.webp",
            alt: "Supreme Whay Unflavored shake splashing out of a jar",
          },
          {
            url: "/product-images/dummy/supreme-whay/gallery-3.webp",
            alt: "Supreme Whay key benefits",
          },
          {
            url: "/product-images/dummy/supreme-whay/unflavored/gallery-4.webp",
            alt: "Supreme Whay Unflavored protein, sugars and fat per 100 g",
          },
        ],
      },
      {
        id: "banana",
        name: "Banana",
        imgUrl: "/product-images/dummy/flavors/banana.webp",
        gallery: [
          {
            url: "/product-images/dummy/supreme-whay/banana/gallery-1.webp",
            alt: "Supreme Whay Banana pouch and shaker bottle",
          },
          {
            url: "/product-images/dummy/supreme-whay/banana/gallery-2.webp",
            alt: "Supreme Whay Banana shake splashing out of a jar",
          },
          {
            url: "/product-images/dummy/supreme-whay/gallery-3.webp",
            alt: "Supreme Whay key benefits",
          },
          {
            url: "/product-images/dummy/supreme-whay/banana/gallery-4.webp",
            alt: "Supreme Whay Banana protein, sugars and fat per 100 g",
          },
        ],
      },
      {
        id: "belgian-chocolate",
        name: "Belgian Chocolate",
        imgUrl: "/product-images/dummy/flavors/belgian-chocolate.webp",
        gallery: [
          {
            url: "/product-images/dummy/supreme-whay/belgian-chocolate/gallery-1.webp",
            alt: "Supreme Whay Belgian Chocolate pouch and shaker bottle",
          },
          {
            url: "/product-images/dummy/supreme-whay/belgian-chocolate/gallery-2.webp",
            alt: "Supreme Whay Belgian Chocolate shake splashing out of a jar",
          },
          {
            url: "/product-images/dummy/supreme-whay/gallery-3.webp",
            alt: "Supreme Whay key benefits",
          },
          {
            url: "/product-images/dummy/supreme-whay/belgian-chocolate/gallery-4.webp",
            alt: "Supreme Whay Belgian Chocolate protein, sugars and fat per 100 g",
          },
        ],
      },
      {
        id: "chocolate",
        name: "Chocolate",
        imgUrl: "/product-images/dummy/flavors/chocolate.webp",
        gallery: [
          {
            url: "/product-images/dummy/supreme-whay/chocolate/gallery-1.webp",
            alt: "Supreme Whay Chocolate pouch and shaker bottle",
          },
          {
            url: "/product-images/dummy/supreme-whay/chocolate/gallery-2.webp",
            alt: "Supreme Whay Chocolate shake splashing out of a jar",
          },
          {
            url: "/product-images/dummy/supreme-whay/gallery-3.webp",
            alt: "Supreme Whay key benefits",
          },
          {
            url: "/product-images/dummy/supreme-whay/chocolate/gallery-4.webp",
            alt: "Supreme Whay Chocolate protein, sugars and fat per 100 g",
          },
        ],
      },
      {
        id: "cookies-and-cream",
        name: "Cookies & Cream",
        imgUrl: "/product-images/dummy/flavors/cookies-and-cream.webp",
        gallery: [
          {
            url: "/product-images/dummy/supreme-whay/cookies-and-cream/gallery-1.webp",
            alt: "Supreme Whay Cookies & Cream pouch and shaker bottle",
          },
          {
            url: "/product-images/dummy/supreme-whay/cookies-and-cream/gallery-2.webp",
            alt: "Supreme Whay Cookies & Cream shake splashing out of a jar",
          },
          {
            url: "/product-images/dummy/supreme-whay/gallery-3.webp",
            alt: "Supreme Whay key benefits",
          },
          {
            url: "/product-images/dummy/supreme-whay/cookies-and-cream/gallery-4.webp",
            alt: "Supreme Whay Cookies & Cream protein, sugars and fat per 100 g",
          },
        ],
      },
      {
        id: "strawberry",
        name: "Strawberry",
        imgUrl: "/product-images/dummy/flavors/strawberry.webp",
        gallery: [
          {
            url: "/product-images/dummy/supreme-whay/strawberry/gallery-1.webp",
            alt: "Supreme Whay Strawberry pouch and shaker bottle",
          },
          {
            url: "/product-images/dummy/supreme-whay/strawberry/gallery-2.webp",
            alt: "Supreme Whay Strawberry shake splashing out of a jar",
          },
          {
            url: "/product-images/dummy/supreme-whay/gallery-3.webp",
            alt: "Supreme Whay key benefits",
          },
          {
            url: "/product-images/dummy/supreme-whay/strawberry/gallery-4.webp",
            alt: "Supreme Whay Strawberry protein, sugars and fat per 100 g",
          },
        ],
      },
      {
        id: "vanilla",
        name: "Vanilla",
        imgUrl: "/product-images/dummy/flavors/vanilla.webp",
        gallery: [
          {
            url: "/product-images/dummy/supreme-whay/vanilla/gallery-1.webp",
            alt: "Supreme Whay Vanilla pouch and shaker bottle",
          },
          {
            url: "/product-images/dummy/supreme-whay/vanilla/gallery-2.webp",
            alt: "Supreme Whay Vanilla shake splashing out of a jar",
          },
          {
            url: "/product-images/dummy/supreme-whay/gallery-3.webp",
            alt: "Supreme Whay key benefits",
          },
          {
            url: "/product-images/dummy/supreme-whay/vanilla/gallery-4.webp",
            alt: "Supreme Whay Vanilla protein, sugars and fat per 100 g",
          },
        ],
      },
    ],
    video: {
      url: "/product-videos/dummy/supreme-whay/promo.mp4",
      label: "Supreme Whay promotional video",
    },
  },
];
