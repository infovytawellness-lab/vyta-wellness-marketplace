import React from 'react'
import Header from "@/components/products/Header";
import Sidebar from "@/components/products/Sidebar";
import "./Products.css";

const Products = () => {
  return (
    <main className="products--container">
      <Header />
      <Sidebar />
      {/* A div, not a <section>: globals.css makes every <section> absolute and full-screen. */}
      <div className="products--content">
        Products
      </div>
    </main>
  )
}

export default Products
