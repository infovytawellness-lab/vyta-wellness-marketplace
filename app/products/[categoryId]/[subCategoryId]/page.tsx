import { Suspense } from "react";
import { notFound } from "next/navigation";
import PreviewProductItem from "@/components/products/PreviewProductItem";
import { findSubCategory, getCategoryTree } from "@/lib/api/products";
import "./SubCategoryPage.css";

type SubCategoryPageProps = PageProps<"/products/[categoryId]/[subCategoryId]">;

// Prerender a page for every sub category, under its own main category.
export async function generateStaticParams() {
  const categories = await getCategoryTree();
  return categories.flatMap((category) =>
    category.subCategories.map((subCategory) => ({
      categoryId: category.id,
      subCategoryId: subCategory.id,
    })),
  );
}

// The page itself doesn't read `params`, so it can render instantly on navigation.
// Only <SubCategoryContent> waits for the URL data, behind a Suspense fallback.
export default function SubCategoryPage({ params }: SubCategoryPageProps) {
  return (
    <div className="products--page">
      <Suspense fallback={<p className="products--loading">Loading…</p>}>
        <SubCategoryContent params={params} />
      </Suspense>
    </div>
  );
}

async function SubCategoryContent({ params }: Pick<SubCategoryPageProps, "params">) {
  const { categoryId, subCategoryId } = await params;
  // 404s for unknown ids, and when the sub category belongs to a different main category.
  const subCategory = await findSubCategory(categoryId, subCategoryId);
  if (!subCategory) notFound();

  return (
    <>
      <h1 className="products--title">{subCategory.name}</h1>

      {subCategory.products.length > 0 ? (
        <ul className="sub-category-page--grid">
          {subCategory.products.map((product) => (
            <li key={product.id}>
              <PreviewProductItem
                product={product}
                href={`/products/${categoryId}/${subCategoryId}/${product.id}`}
              />
            </li>
          ))}
        </ul>
      ) : (
        <p className="sub-category-page--empty">No products in this category yet.</p>
      )}
    </>
  );
}
