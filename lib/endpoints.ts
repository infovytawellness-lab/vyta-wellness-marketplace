export interface Endpoint {
  method: "GET" | "POST" | "PUT";
  path: string;
  auth: boolean;
  group: "Health" | "Catalog" | "Account";
  description: string;
  body?: string;
  result: string;
  usedIn: string;
}

/** Every route registered in the Go backend (internal/server/server.go). */
export const ENDPOINTS: Endpoint[] = [
  { method: "GET", path: "/healthz", auth: false, group: "Health", description: "API liveness", result: '200 {"status":"ok"}', usedIn: "System › Health" },
  { method: "GET", path: "/readyz", auth: false, group: "Health", description: "Database readiness", result: '200 / 503 {"status","database"}', usedIn: "System › Health" },
  { method: "GET", path: "/api/v1/products", auth: false, group: "Catalog", description: "List active products (limit ≤ 100, offset)", result: "200 {data, meta}", usedIn: "Products, Overview" },
  { method: "GET", path: "/api/v1/products/{id}", auth: false, group: "Catalog", description: "Fetch one product by UUID", result: "200 {data} / 404", usedIn: "Product details" },
  { method: "POST", path: "/api/v1/products", auth: false, group: "Catalog", description: "Create a product", body: "sku, name, description, price_cents, currency, stock", result: "201 {data} / 409 / 422", usedIn: "Add product, Import" },
  { method: "POST", path: "/api/v1/auth/register", auth: false, group: "Account", description: "Create an account with a password", body: "email, username, password, first_name, last_name, address, phone_number, emirates_id", result: "201 session", usedIn: "Accounts › Create account" },
  { method: "POST", path: "/api/v1/auth/login", auth: false, group: "Account", description: "Sign in with username or email", body: "login, password", result: "200 session", usedIn: "Sign in" },
  { method: "POST", path: "/api/v1/auth/logout", auth: true, group: "Account", description: "Revoke the current session", result: "204", usedIn: "User menu › Sign out" },
  { method: "GET", path: "/api/v1/auth/me", auth: true, group: "Account", description: "Current account", result: "200 account", usedIn: "Session check, My account" },
  { method: "PUT", path: "/api/v1/auth/me/profile", auth: true, group: "Account", description: "Update profile fields", body: "first_name, last_name, address, phone_number, emirates_id?", result: "200 account", usedIn: "My account › Profile" },
  { method: "POST", path: "/api/v1/auth/me/credentials", auth: true, group: "Account", description: "One-time username + password for social accounts", body: "username, password", result: "200 account", usedIn: "My account › Credentials" },
  { method: "POST", path: "/api/v1/auth/oauth/{provider}/challenge", auth: false, group: "Account", description: "Get a sign-in nonce (google | apple)", result: "200 {nonce}", usedIn: "Sign in › Google / Apple" },
  { method: "POST", path: "/api/v1/auth/oauth/{provider}", auth: false, group: "Account", description: "Sign in with a provider ID token", body: "id_token", result: "200 session", usedIn: "Sign in › Google / Apple" },
  { method: "POST", path: "/api/v1/auth/me/providers/{provider}/challenge", auth: true, group: "Account", description: "Get a linking nonce", result: "200 {nonce}", usedIn: "My account › Sign-in methods" },
  { method: "POST", path: "/api/v1/auth/me/providers/{provider}", auth: true, group: "Account", description: "Link Google or Apple to this account", body: "id_token", result: "204", usedIn: "My account › Sign-in methods" },
];
