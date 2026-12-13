import { Suspense } from "react";
import Link from "next/link";
import { notFound } from "next/navigation";
import { findCategory, productCategories } from "@/lib/data/categories";
import DragScrollList from "@/components/products/DragScrollList";
import PreviewProductItem from "@/components/products/PreviewProductItem";
import "./CategoryPage.css";

// Prerender a page for every main category. (Cache Components is on, so `dynamicParams`
// isn't available; unknown ids are handled with notFound() below.)
export async function generateStaticParams() {
  return productCategories.map((category) => ({ categoryId: category.id }));
}

// The page itself doesn't read `params`, so it can render instantly on navigation.
// Only <CategoryContent> waits for the URL data, behind a Suspense fallback.
export default function CategoryPage({ params }: PageProps<"/products/[categoryId]">) {
  return (
    <div className="products--page">
      <Suspense fallback={<p className="products--loading">Loading…</p>}>
        <CategoryContent params={params} />
      </Suspense>
    </div>
  );
}

async function CategoryContent({ params }: Pick<PageProps<"/products/[categoryId]">, "params">) {
  const { categoryId } = await params;
  const category = findCategory(categoryId);
  if (!category) notFound();

  return (
    <>
      <h1 className="products--title">{category.name}</h1>

      {category.subCategories.length > 0 && (
        <div className="category-page--rows">
          {category.subCategories.map((subCategory) => {
            const subCategoryHref = `/products/${category.id}/${subCategory.id}`;

            return (
              <section key={subCategory.id} className="category-page--row">
                <div className="category-page--row-header">
                  <h2 className="category-page--row-title">
                    <Link href={subCategoryHref}>{subCategory.name}</Link>
                  </h2>
                  <Link href={subCategoryHref} className="category-page--row-link">
                    View all
                  </Link>
                </div>

                {subCategory.products.length > 0 ? (
                  <DragScrollList className="category-page--row-products">
                    {subCategory.products.map((product) => (
                      <li key={product.id}>
                        <PreviewProductItem product={product} />
                      </li>
                    ))}
                  </DragScrollList>
                ) : (
                  <p className="category-page--row-empty">No products in this category yet.</p>
                )}
              </section>
            );
          })}
        </div>
      )}
    </>
  );
}
