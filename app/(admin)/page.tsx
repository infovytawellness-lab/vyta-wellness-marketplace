"use client";

import Link from "next/link";
import { useEffect, useMemo, useState } from "react";
import { useAuth } from "@/components/AuthProvider";
import { IconAlert, IconBox, IconDatabase, IconPulse, IconRefresh, IconTag } from "@/components/Icons";
import { HealthRow } from "@/components/HealthRow";
import { Alert, Badge, Button, Card, PageHeader, Spinner } from "@/components/ui";
import { api } from "@/lib/api";
import { formatDate, formatMoney, LOW_STOCK, relativeTime, stockState } from "@/lib/format";
import type { HealthResult } from "@/lib/types";
import { useProducts } from "@/lib/useProducts";

export default function OverviewPage() {
  const { user } = useAuth();
  const { products, total, loading, error, reload, loadedAt } = useProducts();
  const [live, setLive] = useState<HealthResult | null>(null);
  const [ready, setReady] = useState<HealthResult | null>(null);

  const checkHealth = () => {
    api.healthz().then(setLive);
    api.readyz().then(setReady);
  };
  useEffect(checkHealth, []);

  const stats = useMemo(() => {
    const byCurrency = new Map<string, number>();
    let units = 0, low = 0, out = 0;
    for (const p of products) {
      byCurrency.set(p.currency, (byCurrency.get(p.currency) ?? 0) + p.price_cents * p.stock);
      units += p.stock;
      const s = stockState(p.stock);
      if (s === "low") low++;
      if (s === "out") out++;
    }
    return { byCurrency: [...byCurrency.entries()].sort((a, b) => b[1] - a[1]), units, low, out };
  }, [products]);

  const recent = useMemo(() => [...products].sort((a, b) => b.created_at.localeCompare(a.created_at)).slice(0, 6), [products]);
  const attention = useMemo(() => products.filter((p) => stockState(p.stock) !== "ok").sort((a, b) => a.stock - b.stock).slice(0, 6), [products]);

  return (
    <>
      <PageHeader
        title={`Welcome back${user?.first_name ? `, ${user.first_name}` : ""}`}
        description="A live snapshot of the Vyta Wellness Marketplace catalog and API."
        aside={<Button icon={<IconRefresh size={15} />} onClick={() => { reload(); checkHealth(); }} loading={loading}>Refresh</Button>}
      />

      {error && <Alert tone="error" title="Could not load the catalog">{error}</Alert>}
      {user && !user.profile_complete && (
        <Alert tone="warning" title="Your profile is incomplete">
          Add your name, address, phone number and Emirates ID in <Link href="/account">My account</Link>.
        </Alert>
      )}

      <div className="stat-grid">
        <Stat icon={<IconBox />} label="Active products" value={loading && !loadedAt ? "…" : total.toLocaleString()} foot={<Link href="/products">View catalog →</Link>} />
        <Stat icon={<IconTag />} label="Units in stock" value={loading && !loadedAt ? "…" : stats.units.toLocaleString()} foot={`${products.length} products loaded`} />
        <Stat
          icon={<IconAlert />}
          label="Need attention"
          value={loading && !loadedAt ? "…" : String(stats.low + stats.out)}
          tone={stats.out > 0 ? "red" : stats.low > 0 ? "orange" : undefined}
          foot={`${stats.out} out of stock · ${stats.low} below ${LOW_STOCK}`}
        />
        <Stat
          icon={<IconPulse />}
          label="Inventory value"
          value={stats.byCurrency.length ? formatMoney(stats.byCurrency[0][1], stats.byCurrency[0][0]) : "—"}
          foot={stats.byCurrency.length > 1 ? stats.byCurrency.slice(1).map(([c, v]) => formatMoney(v, c)).join(" · ") : "price × stock"}
        />
      </div>

      <div className="grid-2">
        <Card title="Recently added" actions={<Link href="/products" className="link">All products</Link>}>
          {loading && !loadedAt ? <Spinner /> : recent.length === 0 ? (
            <div className="empty">No products yet. <Link href="/products#add">Add your first product</Link>.</div>
          ) : (
            <table className="mini-table">
              <tbody>
                {recent.map((p) => (
                  <tr key={p.id}>
                    <td><Link href={`/products/${p.id}`} className="strong-link">{p.name}</Link><div className="muted small mono">{p.sku}</div></td>
                    <td className="num">{formatMoney(p.price_cents, p.currency)}</td>
                    <td className="muted small right">{relativeTime(p.created_at)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </Card>

        <Card title="Stock alerts" description={`Products out of stock or below ${LOW_STOCK} units`}>
          {loading && !loadedAt ? <Spinner /> : attention.length === 0 ? (
            <div className="empty">All products are well stocked.</div>
          ) : (
            <table className="mini-table">
              <tbody>
                {attention.map((p) => (
                  <tr key={p.id}>
                    <td><Link href={`/products/${p.id}`} className="strong-link">{p.name}</Link><div className="muted small mono">{p.sku}</div></td>
                    <td className="right">
                      {p.stock <= 0 ? <Badge tone="red">Out of stock</Badge> : <Badge tone="orange">{p.stock} left</Badge>}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </Card>
      </div>

      <div className="grid-2">
        <Card title="API status" actions={<Link href="/system/health" className="link">Details</Link>}>
          <div className="health-rows">
            <HealthRow icon={<IconPulse />} label="API liveness" path="/healthz" r={live} />
            <HealthRow icon={<IconDatabase />} label="Database" path="/readyz" r={ready} />
          </div>
        </Card>
        <Card title="Your account" actions={<Link href="/account" className="link">Manage</Link>}>
          {user && (
            <div className="health-rows">
              <div className="health-row"><span>Signed in as</span><strong>{user.username ?? user.email}</strong></div>
              <div className="health-row"><span>Profile</span>{user.profile_complete ? <Badge tone="green">Complete</Badge> : <Badge tone="orange">Incomplete</Badge>}</div>
              <div className="health-row"><span>Emirates ID</span>{user.emirates_id_on_file ? <Badge tone="green">On file</Badge> : <Badge>Not provided</Badge>}</div>
            </div>
          )}
        </Card>
      </div>
      {loadedAt && <p className="muted small">Catalog loaded {formatDate(new Date(loadedAt).toISOString())}.</p>}
    </>
  );
}

function Stat({ icon, label, value, foot, tone }: { icon: React.ReactNode; label: string; value: string; foot?: React.ReactNode; tone?: "red" | "orange" }) {
  return (
    <div className={`stat ${tone ? `stat-${tone}` : ""}`}>
      <div className="stat-label">{icon}{label}</div>
      <div className="stat-value">{value}</div>
      {foot && <div className="stat-foot">{foot}</div>}
    </div>
  );
}
