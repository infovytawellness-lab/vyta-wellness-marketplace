import type { CreateProductInput, Product } from "./types";

const COLUMNS: (keyof Product)[] = [
  "id", "sku", "slug", "name", "description", "price_cents", "currency", "stock", "is_active", "created_at", "updated_at",
];

function escape(v: unknown): string {
  const s = String(v ?? "");
  return /[",\n\r]/.test(s) ? `"${s.replace(/"/g, '""')}"` : s;
}

export function productsToCsv(products: Product[]): string {
  return [COLUMNS.join(","), ...products.map((p) => COLUMNS.map((c) => escape(p[c])).join(","))].join("\n");
}

export function download(filename: string, content: string, type: string) {
  const url = URL.createObjectURL(new Blob([content], { type }));
  const a = Object.assign(document.createElement("a"), { href: url, download: filename });
  document.body.appendChild(a);
  a.click();
  a.remove();
  URL.revokeObjectURL(url);
}

/** RFC 4180-ish parser: quoted fields, escaped quotes, CRLF. */
export function parseCsv(text: string): string[][] {
  const rows: string[][] = [];
  let row: string[] = [];
  let field = "";
  let quoted = false;
  for (let i = 0; i < text.length; i++) {
    const c = text[i];
    if (quoted) {
      if (c === '"' && text[i + 1] === '"') { field += '"'; i++; }
      else if (c === '"') quoted = false;
      else field += c;
    } else if (c === '"') quoted = true;
    else if (c === ",") { row.push(field); field = ""; }
    else if (c === "\n" || c === "\r") {
      if (c === "\r" && text[i + 1] === "\n") i++;
      row.push(field); field = "";
      if (row.some((f) => f.trim() !== "")) rows.push(row);
      row = [];
    } else field += c;
  }
  row.push(field);
  if (row.some((f) => f.trim() !== "")) rows.push(row);
  return rows;
}

export interface ImportRow {
  line: number;
  input: CreateProductInput;
  problems: string[];
}

function toRow(line: number, r: Record<string, unknown>): ImportRow {
  const problems: string[] = [];
  const str = (k: string) => String(r[k] ?? "").trim();
  let price = Number(str("price_cents"));
  if (str("price_cents") === "" && str("price") !== "") price = Math.round(Number(str("price")) * 100);
  const stock = str("stock") === "" ? 0 : Number(str("stock"));
  if (!str("sku")) problems.push("sku is required");
  if (!str("name")) problems.push("name is required");
  if (!Number.isInteger(price) || price < 0) problems.push("price_cents must be a whole number ≥ 0");
  if (!Number.isInteger(stock) || stock < 0) problems.push("stock must be a whole number ≥ 0");
  const currency = (str("currency") || "AED").toUpperCase();
  if (!/^[A-Z]{3}$/.test(currency)) problems.push("currency must be a 3-letter code");
  return {
    line,
    problems,
    input: { sku: str("sku"), name: str("name"), description: str("description"), price_cents: price, currency, stock },
  };
}

/** Accepts the CSV this panel exports, or a JSON array (or {data: [...]}) of products. */
export function parseImport(text: string, filename: string): ImportRow[] {
  if (filename.toLowerCase().endsWith(".json") || text.trim().startsWith("[") || text.trim().startsWith("{")) {
    const parsed = JSON.parse(text);
    const list: unknown[] = Array.isArray(parsed) ? parsed : Array.isArray(parsed?.data) ? parsed.data : [];
    return list.map((r, i) => toRow(i + 1, (r ?? {}) as Record<string, unknown>));
  }
  const [header, ...rows] = parseCsv(text);
  if (!header) return [];
  const keys = header.map((h) => h.trim().toLowerCase());
  return rows.map((cells, i) => toRow(i + 2, Object.fromEntries(keys.map((k, j) => [k, cells[j] ?? ""]))));
}
