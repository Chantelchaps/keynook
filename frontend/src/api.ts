import { useEffect, useState } from "react";

export type Card = {
  id: number; slug: string; name: string; platform: string; type: string; region: string; genre: string;
  hue: number; listCents: number; minCents: number | null; offerCount: number;
};
export type Offer = { id: number; seller: string; rating: number; sellerSales: number; priceCents: number; stock: number };
export type Product = Card & { description: string; releaseYear: number; offers: Offer[] };
export type FacetValue = { value: string; count: number };
export type StoreResult = { items: Card[]; total: number; page: number; pageSize: number; facets: Record<string, FacetValue[]> };
export type Block = { id: string; kind: string; title: string; endpoint: string; link: string };
export type User = { id: number; email: string; name: string };
export type CartItem = { offerId: number; quantity: number };
export type CartLine = CartItem & {
  unitCents: number; stock: number; seller: string; name: string; slug: string; platform: string; region: string; hue: number;
};
export type Order = {
  id: number; totalCents: number; createdAt: string; summary?: string;
  items?: { name: string; slug: string; seller: string; quantity: number; unitCents: number; keys: string[] }[];
};

/** Call the backend. Throws an Error with a message we can show to the visitor. */
export async function api<T>(path: string, options: { method?: string; body?: unknown; signal?: AbortSignal } = {}): Promise<T> {
  let res: Response;
  try {
    res = await fetch(path, {
      method: options.method ?? (options.body ? "POST" : "GET"),
      headers: { "Content-Type": "application/json" },
      body: options.body ? JSON.stringify(options.body) : undefined,
      signal: options.signal,
    });
  } catch (e) {
    if (options.signal?.aborted) throw e;
    throw new Error("We can't reach the server. Check your connection and try again.");
  }
  const data = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error(data.error ?? "Something went wrong. Please try again.");
  return data as T;
}

/** Load data for a component. When the path changes, the older request is cancelled. */
export function useApi<T>(path: string | null) {
  const [state, setState] = useState<{ data?: T; error?: string; loading: boolean }>({ loading: true });
  const [attempt, setAttempt] = useState(0);
  useEffect(() => {
    if (!path) return;
    const control = new AbortController();
    setState((s) => ({ data: s.data, loading: true })); // keep old data on screen while loading
    api<T>(path, { signal: control.signal })
      .then((data) => setState({ data, loading: false }))
      .catch((e: Error) => { if (!control.signal.aborted) setState({ error: e.message, loading: false }); });
    return () => control.abort();
  }, [path, attempt]);
  return { ...state, retry: () => setAttempt((n) => n + 1) };
}

const euro = new Intl.NumberFormat("en-IE", { style: "currency", currency: "EUR" });
export const money = (cents: number) => euro.format(cents / 100);
