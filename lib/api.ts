import { getToken, notifyUnauthorized } from "./session";
import type {
  Account,
  CreateProductInput,
  CredentialsInput,
  HealthResult,
  Product,
  ProductList,
  ProfileInput,
  Provider,
  RegisterInput,
  Session,
} from "./types";

/** Same-origin prefix; app/backend/[...path]/route.ts forwards it to VYTA_API_URL. */
const BASE = "/backend";

export class ApiError extends Error {
  constructor(
    public status: number,
    public code: string,
    message: string,
    public fields?: Record<string, string>,
  ) {
    super(message);
    this.name = "ApiError";
  }
}

type Options = {
  method?: "GET" | "POST" | "PUT";
  body?: unknown;
  /** Send the stored bearer token. */
  auth?: boolean;
  signal?: AbortSignal;
};

async function request<T>(path: string, opts: Options = {}): Promise<T> {
  const headers: Record<string, string> = { Accept: "application/json" };
  if (opts.body !== undefined) headers["Content-Type"] = "application/json";
  if (opts.auth) {
    const token = getToken();
    if (!token) {
      notifyUnauthorized();
      throw new ApiError(401, "unauthorized", "Your session has expired. Sign in again.");
    }
    headers.Authorization = `Bearer ${token}`;
  }

  let res: Response;
  try {
    res = await fetch(BASE + path, {
      method: opts.method ?? "GET",
      headers,
      body: opts.body !== undefined ? JSON.stringify(opts.body) : undefined,
      signal: opts.signal,
      cache: "no-store",
    });
  } catch (e) {
    if ((e as Error).name === "AbortError") throw e;
    throw new ApiError(0, "network_error", "Could not reach the admin server.");
  }

  if (res.status === 204) return undefined as T;

  const text = await res.text();
  let data: unknown = null;
  if (text) {
    try {
      data = JSON.parse(text);
    } catch {
      data = null;
    }
  }

  if (!res.ok) {
    const err = (data as { error?: { code: string; message: string; fields?: Record<string, string> } } | null)
      ?.error;
    if (res.status === 401 && opts.auth) notifyUnauthorized();
    if (!err) {
      throw new ApiError(
        res.status,
        "unexpected_response",
        `The API returned an unexpected response (HTTP ${res.status}). Check VYTA_API_URL and try again.`,
      );
    }
    throw new ApiError(res.status, err.code, err.message, err.fields);
  }
  return data as T;
}

async function health(path: "/healthz" | "/readyz"): Promise<HealthResult> {
  const started = performance.now();
  try {
    const res = await fetch(BASE + path, { cache: "no-store" });
    const latencyMs = Math.round(performance.now() - started);
    let body: Record<string, string> | null = null;
    try {
      body = await res.json();
    } catch {
      body = null;
    }
    return { ok: res.ok && body?.status === "ok", status: res.status, latencyMs, body, checkedAt: Date.now() };
  } catch {
    return { ok: false, status: 0, latencyMs: Math.round(performance.now() - started), body: null, checkedAt: Date.now() };
  }
}

export const MAX_PAGE = 100;

export const api = {
  // Health
  healthz: () => health("/healthz"),
  readyz: () => health("/readyz"),

  // Catalog
  listProducts: (limit = 20, offset = 0, signal?: AbortSignal) =>
    request<ProductList>(`/api/v1/products?limit=${limit}&offset=${offset}`, { signal }),

  /** Pages through GET /products (max 100 per page) to load the full active catalog. */
  async listAllProducts(signal?: AbortSignal): Promise<{ products: Product[]; total: number }> {
    const products: Product[] = [];
    let total = 0;
    for (let offset = 0, page = 0; page < 200; page++, offset += MAX_PAGE) {
      const res = await api.listProducts(MAX_PAGE, offset, signal);
      total = res.meta.total;
      products.push(...res.data);
      if (res.data.length < MAX_PAGE || products.length >= total) break;
    }
    return { products, total };
  },

  getProduct: (id: string) =>
    request<{ data: Product }>(`/api/v1/products/${encodeURIComponent(id)}`).then((r) => r.data),

  createProduct: (input: CreateProductInput) =>
    request<{ data: Product }>("/api/v1/products", { method: "POST", body: input }).then((r) => r.data),

  // Account and sign-in
  register: (input: RegisterInput) => request<Session>("/api/v1/auth/register", { method: "POST", body: input }),
  login: (login: string, password: string) =>
    request<Session>("/api/v1/auth/login", { method: "POST", body: { login, password } }),
  logout: () => request<void>("/api/v1/auth/logout", { method: "POST", auth: true }),
  me: () => request<Account>("/api/v1/auth/me", { auth: true }),
  updateProfile: (input: ProfileInput) =>
    request<Account>("/api/v1/auth/me/profile", { method: "PUT", auth: true, body: input }),
  setCredentials: (input: CredentialsInput) =>
    request<Account>("/api/v1/auth/me/credentials", { method: "POST", auth: true, body: input }),
  oauthChallenge: (p: Provider) =>
    request<{ nonce: string }>(`/api/v1/auth/oauth/${p}/challenge`, { method: "POST" }),
  oauthLogin: (p: Provider, idToken: string) =>
    request<Session>(`/api/v1/auth/oauth/${p}`, { method: "POST", body: { id_token: idToken } }),
  linkChallenge: (p: Provider) =>
    request<{ nonce: string }>(`/api/v1/auth/me/providers/${p}/challenge`, { method: "POST", auth: true }),
  linkProvider: (p: Provider, idToken: string) =>
    request<void>(`/api/v1/auth/me/providers/${p}`, { method: "POST", auth: true, body: { id_token: idToken } }),
};

export function errorMessage(e: unknown): string {
  if (e instanceof ApiError) {
    switch (e.code) {
      case "provider_unavailable":
        return "This sign-in provider is not configured on the backend yet.";
      case "profile_storage_unavailable":
        return "Emirates ID storage is not configured on the backend (AUTH_EMIRATES_ID_KEY).";
      case "account_conflict":
        return "Those account details or that sign-in method are already in use.";
      case "auth_busy":
        return "The server is busy. Try again in a moment.";
      default:
        return e.message;
    }
  }
  return e instanceof Error ? e.message : "Something went wrong.";
}
