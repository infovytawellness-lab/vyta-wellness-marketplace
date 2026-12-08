export function formatMoney(cents: number, currency: string): string {
  try {
    return new Intl.NumberFormat("en-AE", { style: "currency", currency }).format(cents / 100);
  } catch {
    return `${(cents / 100).toFixed(2)} ${currency}`;
  }
}

/** "12.5" -> 1250. Returns null for anything that isn't a non-negative amount with ≤2 decimals. */
export function toCents(value: string): number | null {
  const v = value.trim().replace(/,/g, "");
  if (!/^\d+(\.\d{0,2})?$/.test(v)) return null;
  const [whole, frac = ""] = v.split(".");
  const cents = Number(whole) * 100 + Number(frac.padEnd(2, "0"));
  return Number.isSafeInteger(cents) ? cents : null;
}

export function formatDate(iso: string): string {
  const d = new Date(iso);
  return isNaN(d.getTime())
    ? "—"
    : d.toLocaleString("en-GB", { day: "2-digit", month: "short", year: "numeric", hour: "2-digit", minute: "2-digit" });
}

export function relativeTime(iso: string | number): string {
  const t = typeof iso === "number" ? iso : new Date(iso).getTime();
  const diff = (Date.now() - t) / 1000;
  const abs = Math.abs(diff);
  const fmt = new Intl.RelativeTimeFormat("en", { numeric: "auto" });
  if (abs < 60) return fmt.format(-Math.round(diff), "second");
  if (abs < 3600) return fmt.format(-Math.round(diff / 60), "minute");
  if (abs < 86400) return fmt.format(-Math.round(diff / 3600), "hour");
  return fmt.format(-Math.round(diff / 86400), "day");
}

/** Mirrors catalog.Slugify in the backend. */
export function slugify(s: string): string {
  return s.toLowerCase().replace(/[^a-z0-9]+/g, "-").replace(/^-+|-+$/g, "");
}

export const LOW_STOCK = 10;

export type StockState = "out" | "low" | "ok";
export function stockState(stock: number): StockState {
  return stock <= 0 ? "out" : stock < LOW_STOCK ? "low" : "ok";
}

export function initials(first: string, last: string, fallback: string): string {
  const s = `${first?.[0] ?? ""}${last?.[0] ?? ""}`.toUpperCase();
  return s || fallback.slice(0, 2).toUpperCase();
}
