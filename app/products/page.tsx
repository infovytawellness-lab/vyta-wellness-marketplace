import React from 'react'
import Header from "@/components/products/Header";
import Sidebar from "@/components/products/Sidebar";
import "./Products.css";

const Products = () => {
  return (
    <main className="products--container">
      <Header />
      <Sidebar />
    </main>
  )
}

export default Products
