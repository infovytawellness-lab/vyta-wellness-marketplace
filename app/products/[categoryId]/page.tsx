import { Suspense } from "react";
import Link from "next/link";
import { notFound } from "next/navigation";
import { findCategory, productCategories } from "@/lib/data/categories";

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
        <ul className="products--subcategory-list">
          {category.subCategories.map((subCategory) => (
            <li key={subCategory.id}>
              <Link href={`/products/${category.id}/${subCategory.id}`}>{subCategory.name}</Link>
            </li>
          ))}
        </ul>
      )}
    </>
  );
}
