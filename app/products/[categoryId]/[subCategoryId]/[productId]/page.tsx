import { Suspense } from "react";
import { notFound } from "next/navigation";
import { findSubCategory, getCategoryTree, getProductDetails } from "@/lib/api/products";
import ProductDetailsView from "./ProductDetailsView";
import "./ProductPage.css";

type ProductPageProps = PageProps<"/products/[categoryId]/[subCategoryId]/[productId]">;

// Prerender a page for every product, under its own sub category.
export async function generateStaticParams() {
  const categories = await getCategoryTree();
  return categories.flatMap((category) =>
    category.subCategories.flatMap((subCategory) =>
      subCategory.products.map((product) => ({
        categoryId: category.id,
        subCategoryId: subCategory.id,
        productId: product.id,
      })),
    ),
  );
}

// The page itself doesn't read `params`, so it can render instantly on navigation.
// Only <ProductContent> waits for the URL data, behind a Suspense fallback.
export default function ProductPage({ params }: ProductPageProps) {
  return (
    <div className="product-page">
      <Suspense fallback={<p className="products--loading">Loading…</p>}>
        <ProductContent params={params} />
      </Suspense>
    </div>
  );
}

async function ProductContent({ params }: Pick<ProductPageProps, "params">) {
  const { categoryId, subCategoryId, productId } = await params;
  // 404s for unknown ids, and when the product belongs to a different sub category.
  const subCategory = await findSubCategory(categoryId, subCategoryId);
  if (!subCategory?.products.some((item) => item.id === productId)) notFound();

  const product = await getProductDetails(productId);
  if (!product) notFound();

  return <ProductDetailsView product={product} />;
}
