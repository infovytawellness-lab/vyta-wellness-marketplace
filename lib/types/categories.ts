export type Product = {
  id: string;
  name: string;
  mainImgUrl: string;
  hoverImgUrl: string;
};

export type SubCategory = {
  id: string;
  name: string;
  products: Product[];
};

export type Category = {
  id: string;
  name: string;
  subCategories: SubCategory[];
};
