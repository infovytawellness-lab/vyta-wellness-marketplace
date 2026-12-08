"use client";

import Link from "next/link";
import { useParams } from "next/navigation";
import { useEffect, useState } from "react";
import { IconArrowLeft, IconRefresh } from "@/components/Icons";
import { StockBadge } from "@/components/products/ProductDrawer";
import { Alert, Badge, Button, Card, CopyButton, DefList, PageHeader, Spinner } from "@/components/ui";
import { api, ApiError, errorMessage } from "@/lib/api";
import { formatDate, formatMoney } from "@/lib/format";
import type { Product } from "@/lib/types";

export default function ProductDetailPage() {
  const { id } = useParams<{ id: string }>();
  const [product, setProduct] = useState<Product | null>(null);
  const [error, setError] = useState<{ notFound: boolean; message: string } | null>(null);
  const [loading, setLoading] = useState(true);

  async function load() {
    setLoading(true);
    setError(null);
    try {
      setProduct(await api.getProduct(id)); // GET /api/v1/products/{id}
    } catch (e) {
      setError({ notFound: e instanceof ApiError && e.status === 404, message: errorMessage(e) });
    } finally {
      setLoading(false);
    }
  }
  useEffect(() => {
    load();
  }, [id]);

  return (
    <>
      <Link href="/products" className="back-crumb"><IconArrowLeft size={15} /> Back to products</Link>
      {loading && !product && <Spinner label="Loading product…" />}
      {error && (
        <Alert tone="error" title={error.notFound ? "Product not found" : "Could not load product"}>
          {error.notFound ? <>No active product has the ID <code>{id}</code>.</> : error.message}
        </Alert>
      )}
      {product && (
        <>
          <PageHeader
            title={product.name}
            description={<span className="mono">{product.sku} · /{product.slug}</span>}
            aside={
              <>
                {product.is_active ? <Badge tone="green">Active</Badge> : <Badge>Inactive</Badge>}
                <Button icon={<IconRefresh size={15} />} onClick={load} loading={loading}>Refresh</Button>
              </>
            }
          />
          <div className="stat-grid three">
            <div className="stat"><div className="stat-label">Price</div><div className="stat-value">{formatMoney(product.price_cents, product.currency)}</div><div className="stat-foot">{product.price_cents} minor units · {product.currency}</div></div>
            <div className="stat"><div className="stat-label">Stock</div><div className="stat-value">{product.stock.toLocaleString()}</div><div className="stat-foot"><StockBadge stock={product.stock} /></div></div>
            <div className="stat"><div className="stat-label">Stock value</div><div className="stat-value">{formatMoney(product.price_cents * product.stock, product.currency)}</div><div className="stat-foot">price × stock</div></div>
          </div>
          <div className="grid-2">
            <Card title="Details">
              <DefList
                items={[
                  { label: "Product ID", value: <span className="mono small">{product.id} <CopyButton value={product.id} /></span> },
                  { label: "SKU", value: <span className="mono">{product.sku}</span> },
                  { label: "Slug", value: <span className="mono">{product.slug}</span> },
                  { label: "Currency", value: product.currency },
                  { label: "Created", value: formatDate(product.created_at) },
                  { label: "Last updated", value: formatDate(product.updated_at) },
                ]}
              />
            </Card>
            <Card title="Description">
              <p className="prewrap" style={{ margin: 0 }}>{product.description || <span className="muted">No description provided.</span>}</p>
            </Card>
          </div>
          <Card title="API response" description={<code>GET /api/v1/products/{product.id}</code>} actions={<CopyButton value={JSON.stringify(product, null, 2)} label="Copy JSON" />}>
            <pre className="code">{JSON.stringify(product, null, 2)}</pre>
          </Card>
          <Alert tone="info">Editing, deactivating and deleting products aren&apos;t available yet — the backend only supports create, list and get.</Alert>
        </>
      )}
    </>
  );
}
