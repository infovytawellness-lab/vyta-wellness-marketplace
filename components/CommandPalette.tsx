"use client";

import { useRouter } from "next/navigation";
import { useEffect, useMemo, useRef, useState } from "react";
import { NAV_LEAVES, notifyHashChange } from "@/lib/nav";
import { useProducts } from "@/lib/useProducts";
import { formatMoney } from "@/lib/format";
import { IconBox, IconChevronRight, IconSearch } from "./Icons";

type Item = { key: string; href: string; title: string; sub: string; kind: "page" | "product" };

export function CommandPalette({ onClose }: { onClose: () => void }) {
  const router = useRouter();
  const { products } = useProducts();
  const [q, setQ] = useState("");
  const [idx, setIdx] = useState(0);
  const inputRef = useRef<HTMLInputElement>(null);

  useEffect(() => inputRef.current?.focus(), []);

  const items = useMemo<Item[]>(() => {
    const term = q.trim().toLowerCase();
    const pages = NAV_LEAVES.filter((l) => !term || `${l.label} ${l.section} ${l.keywords ?? ""}`.toLowerCase().includes(term)).map(
      (l) => ({ key: "p" + l.href, href: l.href, title: l.label, sub: l.section, kind: "page" as const }),
    );
    const prods = term
      ? products
          .filter((p) => `${p.name} ${p.sku} ${p.slug} ${p.id}`.toLowerCase().includes(term))
          .slice(0, 8)
          .map((p) => ({ key: p.id, href: `/products/${p.id}`, title: p.name, sub: `${p.sku} · ${formatMoney(p.price_cents, p.currency)}`, kind: "product" as const }))
      : [];
    return [...pages, ...prods];
  }, [q, products]);

  useEffect(() => setIdx(0), [q]);

  function go(item?: Item) {
    if (!item) return;
    onClose();
    router.push(item.href);
    notifyHashChange(item.href);
  }

  return (
    <div className="overlay overlay-top" onMouseDown={(e) => e.target === e.currentTarget && onClose()}>
      <div className="palette" role="dialog" aria-label="Quick search">
        <div className="palette-input">
          <IconSearch />
          <input
            ref={inputRef}
            value={q}
            placeholder="Search pages and products…"
            onChange={(e) => setQ(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === "Escape") onClose();
              if (e.key === "ArrowDown") { e.preventDefault(); setIdx((i) => Math.min(i + 1, items.length - 1)); }
              if (e.key === "ArrowUp") { e.preventDefault(); setIdx((i) => Math.max(i - 1, 0)); }
              if (e.key === "Enter") go(items[idx]);
            }}
          />
          <kbd>Esc</kbd>
        </div>
        <ul className="palette-list">
          {items.length === 0 && <li className="palette-empty">No results for “{q}”</li>}
          {items.map((it, i) => (
            <li key={it.key}>
              <button className={i === idx ? "active" : ""} onMouseEnter={() => setIdx(i)} onClick={() => go(it)}>
                {it.kind === "product" ? <IconBox /> : <IconChevronRight />}
                <span className="palette-title">{it.title}</span>
                <span className="palette-sub">{it.sub}</span>
              </button>
            </li>
          ))}
        </ul>
      </div>
    </div>
  );
}
