"use client";

import { useState } from "react";
import { Alert, Button, Field, Input, Textarea } from "@/components/ui";
import { api, ApiError, errorMessage } from "@/lib/api";
import { slugify, toCents } from "@/lib/format";
import type { Product } from "@/lib/types";

const CURRENCIES = ["AED", "USD", "EUR", "GBP", "SAR"];

/** Inline panel for POST /api/v1/products, styled like Cloudflare's "Add record". */
export function AddProductForm({ onCreated, onCancel }: { onCreated: (p: Product) => void; onCancel: () => void }) {
  const [form, setForm] = useState({ sku: "", name: "", price: "", currency: "AED", stock: "0", description: "" });
  const [fields, setFields] = useState<Record<string, string>>({});
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const set = (k: keyof typeof form) => (e: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement | HTMLSelectElement>) =>
    setForm((f) => ({ ...f, [k]: e.target.value }));

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    const local: Record<string, string> = {};
    const cents = toCents(form.price);
    const stock = Number(form.stock);
    if (cents === null) local.price_cents = "enter an amount like 49.90";
    if (!Number.isInteger(stock) || stock < 0) local.stock = "must be a whole number ≥ 0";
    if (!form.sku.trim()) local.sku = "is required";
    if (!form.name.trim()) local.name = "is required";
    setFields(local);
    if (Object.keys(local).length) return;

    setBusy(true);
    setError(null);
    try {
      const p = await api.createProduct({
        sku: form.sku,
        name: form.name,
        description: form.description,
        price_cents: cents!,
        currency: form.currency,
        stock,
      });
      onCreated(p);
      setForm({ sku: "", name: "", price: "", currency: form.currency, stock: "0", description: "" });
    } catch (err) {
      if (err instanceof ApiError && err.fields) setFields(err.fields);
      setError(err instanceof ApiError && err.status === 409 ? "A product with this SKU, or a name that produces the same slug, already exists." : errorMessage(err));
    } finally {
      setBusy(false);
    }
  }

  const slug = slugify(form.name);
  return (
    <form className="add-panel" onSubmit={submit}>
      <div className="add-panel-head">
        <h3>Add product</h3>
        <p className="muted">Creates an active product via <code>POST /api/v1/products</code>. SKU is stored uppercase; the slug is generated from the name.</p>
      </div>
      {error && <Alert tone="error">{error}</Alert>}
      <div className="add-grid">
        <Field label="SKU" required error={fields.sku} hint="Max 64 characters">
          <Input value={form.sku} onChange={set("sku")} placeholder="VIT-C-500" maxLength={64} className="mono upper" autoFocus />
        </Field>
        <Field label="Name" required error={fields.name} hint={slug ? <>Slug: <code>{slug}</code></> : "Max 200 characters"}>
          <Input value={form.name} onChange={set("name")} placeholder="Vitamin C 500mg" maxLength={200} />
        </Field>
        <Field label="Price" required error={fields.price_cents}>
          <div className="input-group">
            <select className="input select" value={form.currency} onChange={set("currency")} aria-label="Currency">
              {CURRENCIES.map((c) => <option key={c}>{c}</option>)}
            </select>
            <Input value={form.price} onChange={set("price")} placeholder="49.90" inputMode="decimal" />
          </div>
        </Field>
        <Field label="Stock" error={fields.stock}>
          <Input type="number" min={0} step={1} value={form.stock} onChange={set("stock")} />
        </Field>
      </div>
      <Field label="Description" error={fields.description} hint={`${form.description.length}/5000`}>
        <Textarea value={form.description} onChange={set("description")} rows={3} maxLength={5000} placeholder="Immune support" />
      </Field>
      {fields.currency && <Alert tone="error">Currency {fields.currency}</Alert>}
      <div className="add-actions">
        <Button type="button" variant="ghost" onClick={onCancel}>Cancel</Button>
        <Button type="submit" variant="primary" loading={busy}>Save</Button>
      </div>
    </form>
  );
}
