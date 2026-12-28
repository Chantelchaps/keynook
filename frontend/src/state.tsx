import { createContext, useContext, useEffect, useState, type ReactNode } from "react";
import { api, type CartItem, type User } from "./api";

// Shared by the whole app: who is signed in, and what is in the cart.
type Shop = {
  user: User | null | undefined; // undefined = still checking
  setUser: (u: User | null) => void;
  cart: CartItem[];
  setQuantity: (offerId: number, quantity: number) => void;
  addToCart: (offerId: number) => void;
  clearCart: () => void;
};
const ShopContext = createContext<Shop>(null!);
export const useShop = () => useContext(ShopContext);
export const MAX_QUANTITY = 5;

function savedCart(): CartItem[] {
  try {
    const items = JSON.parse(localStorage.getItem("cart") ?? "[]");
    return Array.isArray(items) ? items.filter((i) => Number.isInteger(i?.offerId) && i.quantity >= 1 && i.quantity <= MAX_QUANTITY) : [];
  } catch {
    return [];
  }
}

export function ShopProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<User | null>();
  const [cart, setCart] = useState(savedCart);

  useEffect(() => {
    api<{ user: User | null }>("/api/auth/me").then((r) => setUser(r.user)).catch(() => setUser(null));
  }, []);

  // The cart lives in the browser so guests can shop before signing in.
  // It stores no prices: the server always calculates those.
  useEffect(() => {
    try { localStorage.setItem("cart", JSON.stringify(cart)); } catch { /* private mode: cart lasts until reload */ }
  }, [cart]);

  const setQuantity = (offerId: number, quantity: number) =>
    setCart((c) => quantity < 1 ? c.filter((i) => i.offerId !== offerId) : c.map((i) => (i.offerId === offerId ? { offerId, quantity } : i)));
  const addToCart = (offerId: number) =>
    setCart((c) => c.some((i) => i.offerId === offerId)
      ? c.map((i) => (i.offerId === offerId ? { offerId, quantity: Math.min(i.quantity + 1, MAX_QUANTITY) } : i))
      : [...c, { offerId, quantity: 1 }]);

  return <ShopContext value={{ user, setUser, cart, setQuantity, addToCart, clearCart: () => setCart([]) }}>{children}</ShopContext>;
}
