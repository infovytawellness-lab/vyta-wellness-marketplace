"use client";

import Link from "next/link";
import { useEffect, useMemo, useState } from "react";
import {
  IconAlert, IconBook, IconChevronDown, IconChevronLeft, IconChevronRight, IconChevronsUpDown, IconChevronUp,
  IconDownload, IconFilter, IconInfo, IconPlus, IconRefresh, IconSearch, IconSettings, IconUpload, IconX,
} from "@/components/Icons";
import { AddProductForm } from "@/components/products/AddProductForm";
import { ImportDialog } from "@/components/products/ImportDialog";
import { ProductDrawer, StockBadge } from "@/components/products/ProductDrawer";
import { Alert, Button, Dot, PageHeader, Popover, useToast } from "@/components/ui";
import { download, productsToCsv } from "@/lib/csv";
import { HASH_EVENT } from "@/lib/nav";
import { formatDate, formatMoney, LOW_STOCK, stockState, type StockState } from "@/lib/format";
import type { Product } from "@/lib/types";
import { addProductToCache, useProducts } from "@/lib/useProducts";

type ColKey = "sku" | "price" | "stock" | "status" | "description" | "created" | "updated";
type SortKey = "name" | "sku" | "price" | "stock" | "created" | "updated";

const COLS: { key: ColKey; label: string; sort?: SortKey; info?: string }[] = [
  { key: "sku", label: "SKU", sort: "sku", info: "Unique stock-keeping unit, stored uppercase" },
  { key: "price", label: "Price", sort: "price", info: "Stored as integer minor units (price_cents)" },
  { key: "stock", label: "Stock", sort: "stock", info: `Low stock is below ${LOW_STOCK} units` },
  { key: "status", label: "Status" },
  { key: "description", label: "Description" },
  { key: "created", label: "Created", sort: "created" },
  { key: "updated", label: "Updated", sort: "updated" },
];

const DEFAULT_COLS: Record<ColKey, boolean> = { sku: true, price: true, stock: true, status: true, description: false, created: true, updated: false };

export default function ProductsPage() {
  const toast = useToast();
  const { products, total, loading, error, reload } = useProducts();

  const [query, setQuery] = useState("");
  const [stockFilter, setStockFilter] = useState<StockState | "all">("all");
  const [currencies, setCurrencies] = useState<string[]>([]);
  const [cols, setCols] = useState(DEFAULT_COLS);
  const [pageSize, setPageSize] = useState(25);
  const [page, setPage] = useState(0);
  const [sort, setSort] = useState<{ key: SortKey; dir: 1 | -1 }>({ key: "created", dir: -1 });
  const [selected, setSelected] = useState<Set<string>>(new Set());
  const [showAdd, setShowAdd] = useState(false);
  const [showImport, setShowImport] = useState(false);
  const [recsOpen, setRecsOpen] = useState(false);
  const [viewing, setViewing] = useState<Product | null>(null);

  // Sidebar links: /products#add and /products#import
  useEffect(() => {
    const apply = (hash: string) => {
      if (hash === "#add") setShowAdd(true);
      if (hash === "#import") setShowImport(true);
    };
    const onHashChange = () => apply(location.hash);
    const onNav = (e: Event) => apply((e as CustomEvent<string>).detail);
    apply(location.hash);
    window.addEventListener("hashchange", onHashChange);
    window.addEventListener(HASH_EVENT, onNav);
    return () => {
      window.removeEventListener("hashchange", onHashChange);
      window.removeEventListener(HASH_EVENT, onNav);
    };
  }, []);

  const clearHash = () => {
    if (location.hash) {
      history.replaceState(null, "", location.pathname);
      window.dispatchEvent(new HashChangeEvent("hashchange"));
    }
  };

  const allCurrencies = useMemo(() => [...new Set(products.map((p) => p.currency))].sort(), [products]);

  const filtered = useMemo(() => {
    const term = query.trim().toLowerCase();
    const list = products.filter(
      (p) =>
        (!term || `${p.name} ${p.sku} ${p.slug} ${p.id} ${p.description}`.toLowerCase().includes(term)) &&
        (stockFilter === "all" || stockState(p.stock) === stockFilter) &&
        (currencies.length === 0 || currencies.includes(p.currency)),
    );
    const val = (p: Product): string | number =>
      ({ name: p.name.toLowerCase(), sku: p.sku, price: p.price_cents, stock: p.stock, created: p.created_at, updated: p.updated_at })[sort.key];
    return list.sort((a, b) => (val(a) < val(b) ? -sort.dir : val(a) > val(b) ? sort.dir : 0));
  }, [products, query, stockFilter, currencies, sort]);

  const pages = Math.max(1, Math.ceil(filtered.length / pageSize));
  const current = Math.min(page, pages - 1);
  const rows = filtered.slice(current * pageSize, current * pageSize + pageSize);
  useEffect(() => setPage(0), [query, stockFilter, currencies, pageSize]);

  const recs = useMemo(() => {
    const out = products.filter((p) => p.stock <= 0);
    const low = products.filter((p) => p.stock > 0 && p.stock < LOW_STOCK);
    const noDesc = products.filter((p) => !p.description.trim());
    const free = products.filter((p) => p.price_cents === 0);
    return [
      out.length && { tone: "red", text: `${out.length} product${out.length > 1 ? "s are" : " is"} out of stock`, action: () => setStockFilter("out") },
      low.length && { tone: "orange", text: `${low.length} product${low.length > 1 ? "s have" : " has"} fewer than ${LOW_STOCK} units left`, action: () => setStockFilter("low") },
      noDesc.length && { tone: "gray", text: `${noDesc.length} product${noDesc.length > 1 ? "s have" : " has"} no description`, action: () => setQuery("") },
      free.length && { tone: "gray", text: `${free.length} product${free.length > 1 ? "s are" : " is"} priced at 0`, action: () => setSort({ key: "price", dir: 1 }) },
    ].filter(Boolean) as { tone: "red" | "orange" | "gray"; text: string; action: () => void }[];
  }, [products]);

  const filterCount = (stockFilter !== "all" ? 1 : 0) + currencies.length;
  const allOnPage = rows.length > 0 && rows.every((r) => selected.has(r.id));

  function toggleSort(key?: SortKey) {
    if (!key) return;
    setSort((s) => (s.key === key ? { key, dir: s.dir === 1 ? -1 : 1 } : { key, dir: 1 }));
  }

  function exportAs(kind: "csv" | "json", list: Product[]) {
    const stamp = new Date().toISOString().slice(0, 10);
    if (kind === "csv") download(`vyta-products-${stamp}.csv`, productsToCsv(list), "text/csv");
    else download(`vyta-products-${stamp}.json`, JSON.stringify(list, null, 2), "application/json");
    toast("success", `Exported ${list.length} product${list.length === 1 ? "" : "s"}`);
  }

  const visibleCols = COLS.filter((c) => cols[c.key]);

  return (
    <>
      <PageHeader
        title="Products for Vyta Marketplace"
        description="Manage the wellness products customers can browse and buy in the marketplace catalog."
        aside={
          <>
            <span className="pill pill-gray">Catalog: Active</span>
            <Link href="/system/api"><Button icon={<IconBook size={15} />}>API documentation</Button></Link>
          </>
        }
      />

      <div className={`recs ${recsOpen ? "open" : ""}`}>
        <button className="recs-head" onClick={() => setRecsOpen((o) => !o)}>
          <span>Recommendations</span>
          {recs.length > 0 && <span className="count-badge">{recs.length}</span>}
          <IconChevronDown size={16} className={`chev-right ${recsOpen ? "flip" : ""}`} />
        </button>
        {recsOpen && (
          <ul className="recs-list">
            {recs.length === 0 && <li className="muted">Nothing to fix — your catalog looks healthy.</li>}
            {recs.map((r) => (
              <li key={r.text}>
                <IconAlert size={15} className={`text-${r.tone}`} />
                <span>{r.text}</span>
                <button className="link" onClick={r.action}>Review</button>
              </li>
            ))}
          </ul>
        )}
      </div>

      <div className="toolbar">
        <div className="search">
          <IconSearch size={16} />
          <input value={query} onChange={(e) => setQuery(e.target.value)} placeholder="Search products by name, SKU, slug or ID" />
          {query && <button className="icon-btn" onClick={() => setQuery("")} aria-label="Clear search"><IconX size={14} /></button>}
        </div>

        <Popover
          width={280}
          trigger={(open, toggle) => (
            <Button icon={<IconFilter size={15} />} onClick={toggle} className={open ? "is-open" : ""}>
              Filters{filterCount > 0 && <span className="count-badge">{filterCount}</span>}
            </Button>
          )}
        >
          {() => (
            <div className="menu pad">
              <div className="menu-label">Stock</div>
              {(["all", "ok", "low", "out"] as const).map((s) => (
                <label key={s} className="check-row">
                  <input type="radio" name="stock" checked={stockFilter === s} onChange={() => setStockFilter(s)} />
                  {{ all: "All products", ok: "In stock", low: `Low stock (< ${LOW_STOCK})`, out: "Out of stock" }[s]}
                </label>
              ))}
              {allCurrencies.length > 0 && <div className="menu-label">Currency</div>}
              {allCurrencies.map((c) => (
                <label key={c} className="check-row">
                  <input type="checkbox" checked={currencies.includes(c)} onChange={(e) => setCurrencies((cur) => (e.target.checked ? [...cur, c] : cur.filter((x) => x !== c)))} />
                  {c}
                </label>
              ))}
              {filterCount > 0 && <button className="link menu-reset" onClick={() => { setStockFilter("all"); setCurrencies([]); }}>Clear filters</button>}
            </div>
          )}
        </Popover>

        <Popover
          width={250}
          trigger={(open, toggle) => <Button icon={<IconSettings size={15} />} onClick={toggle} className={open ? "is-open" : ""}>Display options</Button>}
        >
          {() => (
            <div className="menu pad">
              <div className="menu-label">Columns</div>
              {COLS.map((c) => (
                <label key={c.key} className="check-row">
                  <input type="checkbox" checked={cols[c.key]} onChange={(e) => setCols((s) => ({ ...s, [c.key]: e.target.checked }))} />
                  {c.label}
                </label>
              ))}
              <div className="menu-label">Rows per page</div>
              <div className="seg">
                {[10, 25, 50, 100].map((n) => (
                  <button key={n} className={pageSize === n ? "active" : ""} onClick={() => setPageSize(n)}>{n}</button>
                ))}
              </div>
              <button className="link menu-reset" onClick={() => { setCols(DEFAULT_COLS); setPageSize(25); }}>Reset to default</button>
            </div>
          )}
        </Popover>

        <Button icon={<IconUpload size={15} />} onClick={() => setShowImport(true)}>Import</Button>

        <Popover
          width={200}
          trigger={(_, toggle) => <Button icon={<IconDownload size={15} />} onClick={toggle} disabled={!products.length}>Export</Button>}
        >
          {(close) => (
            <div className="menu">
              <div className="menu-label">{filtered.length} product{filtered.length === 1 ? "" : "s"} in view</div>
              <button className="menu-item" onClick={() => { exportAs("csv", filtered); close(); }}>Export as CSV</button>
              <button className="menu-item" onClick={() => { exportAs("json", filtered); close(); }}>Export as JSON</button>
            </div>
          )}
        </Popover>

        <Button variant="primary" icon={<IconPlus size={16} />} onClick={() => setShowAdd(true)}>Add product</Button>
      </div>

      {showAdd && (
        <AddProductForm
          onCancel={() => { setShowAdd(false); clearHash(); }}
          onCreated={(p) => {
            addProductToCache(p);
            toast("success", `Created ${p.name}`);
          }}
        />
      )}

      {error && (
        <Alert tone="error" title="Could not load products">
          {error} <button className="link" onClick={reload}>Retry</button>
        </Alert>
      )}

      <div className="table-card">
        <div className="table-banner">
          {selected.size > 0 ? (
            <div className="bulk">
              <strong>{selected.size} selected</strong>
              <button className="link" onClick={() => exportAs("csv", products.filter((p) => selected.has(p.id)))}>Export CSV</button>
              <button className="link" onClick={() => exportAs("json", products.filter((p) => selected.has(p.id)))}>Export JSON</button>
              <button className="link muted" onClick={() => setSelected(new Set())}>Clear selection</button>
            </div>
          ) : (
            <span>
              You have <strong>{total.toLocaleString()}</strong> active product{total === 1 ? "" : "s"} in the catalog
              {filtered.length !== products.length && <> · showing <strong>{filtered.length}</strong> matching</>}.
            </span>
          )}
          <button className="icon-btn" onClick={reload} title="Reload" aria-label="Reload products">
            <IconRefresh size={15} className={loading ? "spin" : ""} />
          </button>
        </div>

        <div className="table-scroll">
          <table className="table">
            <thead>
              <tr>
                <th className="col-check">
                  <input
                    type="checkbox"
                    aria-label="Select page"
                    checked={allOnPage}
                    onChange={() => setSelected((s) => {
                      const n = new Set(s);
                      rows.forEach((r) => (allOnPage ? n.delete(r.id) : n.add(r.id)));
                      return n;
                    })}
                  />
                </th>
                <th className="col-icon"><IconInfo size={14} className="muted" /></th>
                <SortTh label="Name" active={sort.key === "name"} dir={sort.dir} onClick={() => toggleSort("name")} info="Product name; the slug is derived from it" />
                {visibleCols.map((c) => (
                  <SortTh key={c.key} label={c.label} info={c.info} active={sort.key === c.sort} dir={sort.dir} onClick={c.sort ? () => toggleSort(c.sort) : undefined} />
                ))}
                <th className="col-action" />
              </tr>
            </thead>
            <tbody>
              {loading && products.length === 0 &&
                Array.from({ length: 6 }).map((_, i) => (
                  <tr key={i} className="skeleton-row"><td colSpan={visibleCols.length + 4}><span className="skeleton" /></td></tr>
                ))}
              {!loading && rows.length === 0 && (
                <tr>
                  <td colSpan={visibleCols.length + 4} className="empty-cell">
                    {products.length === 0 ? (
                      <>No products yet. <button className="link" onClick={() => setShowAdd(true)}>Add your first product</button> or <button className="link" onClick={() => setShowImport(true)}>import a file</button>.</>
                    ) : (
                      <>No products match your search or filters.</>
                    )}
                  </td>
                </tr>
              )}
              {rows.map((p) => {
                const s = stockState(p.stock);
                return (
                  <tr key={p.id} className={selected.has(p.id) ? "is-selected" : ""}>
                    <td className="col-check">
                      <input
                        type="checkbox"
                        aria-label={`Select ${p.name}`}
                        checked={selected.has(p.id)}
                        onChange={() => setSelected((cur) => {
                          const n = new Set(cur);
                          if (n.has(p.id)) n.delete(p.id); else n.add(p.id);
                          return n;
                        })}
                      />
                    </td>
                    <td className="col-icon">
                      {s !== "ok" && <span title={s === "out" ? "Out of stock" : "Low stock"}><IconAlert size={15} className={s === "out" ? "text-red" : "text-orange"} /></span>}
                    </td>
                    <td className="cell-name">
                      <button className="name-btn" onClick={() => setViewing(p)} title={p.name}>{p.name}</button>
                      <span className="muted small mono">/{p.slug}</span>
                    </td>
                    {cols.sku && <td className="mono">{p.sku}</td>}
                    {cols.price && <td className="num">{formatMoney(p.price_cents, p.currency)}</td>}
                    {cols.stock && <td><StockBadge stock={p.stock} /></td>}
                    {cols.status && <td><span className="status"><Dot tone={p.is_active ? "green" : "gray"} />{p.is_active ? "Active" : "Inactive"}</span></td>}
                    {cols.description && <td className="truncate muted" style={{ maxWidth: 260 }}>{p.description || "—"}</td>}
                    {cols.created && <td className="muted nowrap">{formatDate(p.created_at)}</td>}
                    {cols.updated && <td className="muted nowrap">{formatDate(p.updated_at)}</td>}
                    <td className="col-action"><button className="row-action" onClick={() => setViewing(p)}>View</button></td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>

        <div className="table-foot">
          <span className="muted small">
            {filtered.length ? `${current * pageSize + 1}–${Math.min(filtered.length, (current + 1) * pageSize)} of ${filtered.length}` : "0 results"}
          </span>
          <div className="pager">
            <button className="icon-btn" disabled={current === 0} onClick={() => setPage(current - 1)} aria-label="Previous page"><IconChevronLeft /></button>
            <span className="small">Page {current + 1} of {pages}</span>
            <button className="icon-btn" disabled={current >= pages - 1} onClick={() => setPage(current + 1)} aria-label="Next page"><IconChevronRight /></button>
          </div>
        </div>
      </div>

      {showImport && (
        <ImportDialog
          onClose={() => { setShowImport(false); clearHash(); }}
          onCreated={(p) => addProductToCache(p)}
        />
      )}
      {viewing && <ProductDrawer product={viewing} onClose={() => setViewing(null)} />}
    </>
  );
}

function SortTh({ label, info, active, dir, onClick }: { label: string; info?: string; active?: boolean; dir: 1 | -1; onClick?: () => void }) {
  return (
    <th>
      <span className={`th ${onClick ? "sortable" : ""}`} onClick={onClick}>
        {label}
        {info && <span title={info}><IconInfo size={13} className="muted" /></span>}
        {onClick && (active ? (dir === 1 ? <IconChevronUp size={14} /> : <IconChevronDown size={14} />) : <IconChevronsUpDown size={14} className="muted" />)}
      </span>
    </th>
  );
}
