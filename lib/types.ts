// Shapes mirror the Go backend (internal/catalog/product.go, internal/auth/account.go).

export interface Product {
  id: string;
  sku: string;
  slug: string;
  name: string;
  description: string;
  price_cents: number;
  currency: string;
  stock: number;
  is_active: boolean;
  created_at: string;
  updated_at: string;
}

export interface ProductList {
  data: Product[];
  meta: { total: number; limit: number; offset: number };
}

export interface CreateProductInput {
  sku: string;
  name: string;
  description: string;
  price_cents: number;
  currency: string;
  stock: number;
}

export interface Account {
  id: string;
  email: string;
  username: string | null;
  first_name: string;
  last_name: string;
  address: string;
  phone_number: string;
  emirates_id_on_file: boolean;
  profile_complete: boolean;
}

export interface Session {
  access_token: string;
  token_type: string;
  expires_at: string;
  user: Account;
}

export interface ProfileInput {
  first_name: string;
  last_name: string;
  address: string;
  phone_number: string;
  /** Omit once an Emirates ID is on file to keep the stored value. */
  emirates_id?: string;
}

export interface CredentialsInput {
  username: string;
  password: string;
}

export interface RegisterInput extends ProfileInput, CredentialsInput {
  email: string;
  emirates_id: string;
}

export type Provider = "google" | "apple";

export interface HealthResult {
  ok: boolean;
  status: number;
  latencyMs: number;
  body: Record<string, string> | null;
  checkedAt: number;
}
