import Link from "next/link";
import type { SubCategory } from "@/lib/types/categories";
import DragScrollList from "./DragScrollList";
import PreviewProductItem from "./PreviewProductItem";
import "./SubCategoryRow.css";

type SubCategoryRowProps = {
  categoryId: string;
  subCategory: SubCategory;
  /** Heading level for the sub category name, to fit the page's outline. */
  headingAs?: "h2" | "h3";
};

// One sub category as a row: its name and a "View all" link, then its products in a single
// line that scrolls sideways (scrollbar, swipe or mouse drag).
const SubCategoryRow = ({ categoryId, subCategory, headingAs: Heading = "h2" }: SubCategoryRowProps) => {
  const subCategoryHref = `/products/${categoryId}/${subCategory.id}`;

  return (
    <section className="subcategory-row">
      <div className="subcategory-row--header">
        <Heading className="subcategory-row--title">
          <Link href={subCategoryHref}>{subCategory.name}</Link>
        </Heading>
        <Link href={subCategoryHref} className="subcategory-row--link">
          View all
        </Link>
      </div>

      {subCategory.products.length > 0 ? (
        <DragScrollList className="subcategory-row--products">
          {subCategory.products.map((product) => (
            <li key={product.id}>
              <PreviewProductItem product={product} href={`${subCategoryHref}/${product.id}`} />
            </li>
          ))}
        </DragScrollList>
      ) : (
        <p className="subcategory-row--empty">No products in this category yet.</p>
      )}
    </section>
  );
};

export default SubCategoryRow;
