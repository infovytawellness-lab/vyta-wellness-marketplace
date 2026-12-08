"use client";

import Link from "next/link";
import { Badge, Button, CopyButton, DefList, Drawer } from "@/components/ui";
import { IconExternal } from "@/components/Icons";
import { formatDate, formatMoney, stockState } from "@/lib/format";
import type { Product } from "@/lib/types";

export function StockBadge({ stock }: { stock: number }) {
  const s = stockState(stock);
  return s === "out" ? <Badge tone="red">Out of stock</Badge> : s === "low" ? <Badge tone="orange">Low · {stock}</Badge> : <Badge tone="green">{stock} in stock</Badge>;
}

export function ProductDrawer({ product: p, onClose }: { product: Product; onClose: () => void }) {
  return (
    <Drawer
      title={p.name}
      subtitle={<span className="mono">{p.sku}</span>}
      onClose={onClose}
      footer={
        <>
          <span className="muted small grow">The API does not support editing or deleting products yet.</span>
          <Link href={`/products/${p.id}`}><Button icon={<IconExternal size={14} />}>Open page</Button></Link>
        </>
      }
    >
      <DefList
        items={[
          { label: "ID", value: <span className="mono small">{p.id} <CopyButton value={p.id} /></span> },
          { label: "SKU", value: <span className="mono">{p.sku} <CopyButton value={p.sku} /></span> },
          { label: "Slug", value: <span className="mono">{p.slug}</span> },
          { label: "Price", value: <>{formatMoney(p.price_cents, p.currency)} <span className="muted small">({p.price_cents} minor units)</span></> },
          { label: "Stock", value: <StockBadge stock={p.stock} /> },
          { label: "Status", value: p.is_active ? <Badge tone="green">Active</Badge> : <Badge>Inactive</Badge> },
          { label: "Created", value: formatDate(p.created_at) },
          { label: "Updated", value: formatDate(p.updated_at) },
        ]}
      />
      <h4 className="drawer-section">Description</h4>
      <p className="prewrap">{p.description || <span className="muted">No description.</span>}</p>
      <h4 className="drawer-section">API response <CopyButton value={JSON.stringify(p, null, 2)} label="Copy JSON" /></h4>
      <pre className="code">{JSON.stringify(p, null, 2)}</pre>
    </Drawer>
  );
}
