import Link from "next/link";
import { getCategoryTree } from "@/lib/api/products";
import SubCategoryRow from "@/components/products/SubCategoryRow";

// Every main category, each with its sub categories as rows of products
// (the same rows as on /products/[categoryId]). Header and sidebar come from ./layout.tsx.
const Products = async () => {
  const categories = await getCategoryTree();

  return (
    <div className="products--page">
      <h1 className="products--title">All Products</h1>

      <div className="all-products-page--categories">
        {categories.map((category) => (
          <div key={category.id} className="all-products-page--category">
            <div className="all-products-page--category-header">
              <h2 className="all-products-page--category-title">
                <Link href={`/products/${category.id}`}>{category.name}</Link>
              </h2>
              <Link href={`/products/${category.id}`} className="all-products-page--category-link">
                View category
              </Link>
            </div>

            {category.subCategories.length > 0 && (
              <div className="all-products-page--rows">
                {category.subCategories.map((subCategory) => (
                  <SubCategoryRow
                    key={subCategory.id}
                    categoryId={category.id}
                    subCategory={subCategory}
                    headingAs="h3"
                  />
                ))}
              </div>
            )}
          </div>
        ))}
      </div>
    </div>
  );
};

export default Products;
