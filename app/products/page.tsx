import React from 'react'

// Header, sidebar and the category data now live in ./layout.tsx and lib/data/categories.ts,
// so they are shared with the /products/[categoryId] pages.
const Products = () => {
  return (
    <div className="products--page">
      <h1 className="products--title">All Products</h1>
    </div>
  )
}

export default Products
