import { cacheLife } from "next/cache";
import { apiRequest } from "@/lib/api/client";
import { API_ROUTES } from "@/lib/constants/api";
import { productDetails } from "@/lib/data/productDetails";
import type { Category, SubCategory } from "@/lib/types/categories";
import type { ProductDetails } from "@/lib/types/products";

/**
 * Every main category with its sub categories and their products. Server only.
 *
 * Cached and shared by all the product pages; refreshed from the API about once a minute.
 * Throws ApiError when the API can't be reached (failures aren't cached).
 */
export async function getCategoryTree(): Promise<Category[]> {
  "use cache";
  cacheLife("minutes");

  const { data } = await apiRequest<{ data: Category[] }>(API_ROUTES.product.categoryTree);
  return data;
}

/** One main category, or undefined when the id is unknown. */
export const findCategory = async (categoryId: string): Promise<Category | undefined> =>
  (await getCategoryTree()).find((category) => category.id === categoryId);

/** One sub category, or undefined when it's unknown or belongs to a different main category. */
export const findSubCategory = async (
  categoryId: string,
  subCategoryId: string,
): Promise<SubCategory | undefined> =>
  (await findCategory(categoryId))?.subCategories.find((sub) => sub.id === subCategoryId);

/**
 * Details for one product, or undefined when there are none.
 *
 * TODO: request these from the API by productId (apiRequest in ./client). It's async already,
 * so the product page won't need to change how it calls this.
 */
export const getProductDetails = async (productId: string): Promise<ProductDetails | undefined> =>
  productDetails.find((product) => product.id === productId);
