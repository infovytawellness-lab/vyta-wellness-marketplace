"use client";

import { useCallback, useEffect, useState } from "react";
import { api, errorMessage } from "./api";
import type { Product } from "./types";

type State = { products: Product[]; total: number; loadedAt: number };

// Shared across pages so Overview, Products and the Ctrl K palette load the catalog once.
let cache: State | null = null;
let inflight: Promise<State> | null = null;
const listeners = new Set<(s: State) => void>();

function publish(s: State) {
  cache = s;
  listeners.forEach((l) => l(s));
}

async function fetchAll(): Promise<State> {
  if (!inflight) {
    inflight = api
      .listAllProducts()
      .then(({ products, total }) => {
        const s = { products, total, loadedAt: Date.now() };
        publish(s);
        return s;
      })
      .finally(() => {
        inflight = null;
      });
  }
  return inflight;
}

export function addProductToCache(p: Product) {
  if (!cache) return;
  publish({ ...cache, products: [p, ...cache.products.filter((x) => x.id !== p.id)], total: cache.total + 1 });
}

export function useProducts() {
  const [state, setState] = useState<State | null>(cache);
  const [loading, setLoading] = useState(!cache);
  const [error, setError] = useState<string | null>(null);

  const reload = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      await fetchAll();
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    listeners.add(setState);
    if (!cache) reload();
    return () => {
      listeners.delete(setState);
    };
  }, [reload]);

  return { products: state?.products ?? [], total: state?.total ?? 0, loadedAt: state?.loadedAt, loading, error, reload };
}
