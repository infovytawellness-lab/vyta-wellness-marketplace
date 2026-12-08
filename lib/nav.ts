export interface NavLeaf {
  href: string;
  label: string;
  section: string;
  keywords?: string;
}

export const NAV_LEAVES: NavLeaf[] = [
  { href: "/", label: "Overview", section: "Dashboard", keywords: "home stats" },
  { href: "/products", label: "Products", section: "Catalog", keywords: "catalog inventory sku" },
  { href: "/products#add", label: "Add product", section: "Catalog", keywords: "create new" },
  { href: "/products#import", label: "Import products", section: "Catalog", keywords: "csv json upload" },
  { href: "/account", label: "My account", section: "Accounts", keywords: "profile me" },
  { href: "/account#methods", label: "Sign-in methods", section: "Accounts", keywords: "google apple link" },
  { href: "/accounts/new", label: "Create account", section: "Accounts", keywords: "register user customer" },
  { href: "/system/health", label: "Health", section: "System", keywords: "status database uptime" },
  { href: "/system/api", label: "API reference", section: "System", keywords: "endpoints docs" },
];

export function labelForPath(path: string): { label: string; sub: string } | null {
  if (path.startsWith("/products/") && path.length > 10) return { label: "Product details", sub: "Catalog / Products" };
  const leaf = NAV_LEAVES.find((l) => l.href === path);
  return leaf ? { label: leaf.label, sub: leaf.section } : null;
}

export const HASH_EVENT = "vyta:hash";

/**
 * Next.js client navigation to "#hash" on the same page doesn't fire hashchange, and the URL
 * updates asynchronously, so pages also listen for this event, which carries the target hash.
 */
export function notifyHashChange(href: string) {
  const i = href.indexOf("#");
  window.dispatchEvent(new CustomEvent(HASH_EVENT, { detail: i >= 0 ? href.slice(i) : "" }));
}
