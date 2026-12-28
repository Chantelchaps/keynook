import { useEffect, useMemo, useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { api, money, type CartLine } from "../api";
import { Cover, Notice } from "../components";
import { MAX_QUANTITY, useShop } from "../state";

export default function Cart() {
  const { user, cart, setQuantity, clearCart } = useShop();
  const [quote, setQuote] = useState<{ lines: CartLine[]; totalCents: number }>();
  const [method, setMethod] = useState("test-ok");
  const [error, setError] = useState("");
  const [paying, setPaying] = useState(false);
  const [refresh, setRefresh] = useState(0);
  const navigate = useNavigate();
  const cartText = JSON.stringify(cart);

  // One key per cart content. Pressing Pay again after a lost connection sends the
  // same key, so the server knows it is the same purchase and never sells twice.
  const idempotencyKey = useMemo(() => crypto.randomUUID(), [cartText]);

  // Ask the server for current prices whenever the cart changes.
  useEffect(() => {
    if (cart.length === 0) return;
    const control = new AbortController();
    api<{ lines: CartLine[]; totalCents: number }>("/api/cart/quote", { body: { items: cart }, signal: control.signal })
      .then((q) => {
        setQuote(q);
        // Forget offers that no longer exist, so they cannot block checkout.
        cart.filter((i) => !q.lines.some((l) => l.offerId === i.offerId)).forEach((i) => setQuantity(i.offerId, 0));
      })
      .catch((e: Error) => { if (!control.signal.aborted) setError(e.message); });
    return () => control.abort();
  }, [cartText, refresh]);

  if (cart.length === 0) return (
    <main className="wrap"><h1>Your cart</h1><div className="notice"><p>Your cart is empty.</p><Link className="button" to="/store">Browse the store</Link></div></main>
  );

  const pay = async () => {
    if (!quote) return;
    setPaying(true);
    setError("");
    try {
      const { orderId } = await api<{ orderId: number }>("/api/checkout", {
        body: { items: cart, paymentMethod: method, expectedTotalCents: quote.totalCents, idempotencyKey },
      });
      navigate(`/orders/${orderId}`, { state: { justBought: true } });
      clearCart();
    } catch (e) {
      setError((e as Error).message);
      setPaying(false);
      setRefresh((n) => n + 1); // prices or stock may have changed
    }
  };
  const short = quote?.lines.find((l) => l.quantity > l.stock);
  const upToDate = quote && JSON.stringify(quote.lines.map((l) => [l.offerId, l.quantity]).sort()) === JSON.stringify(cart.map((i) => [i.offerId, i.quantity]).sort());

  return (
    <main className="wrap">
      <h1>Your cart</h1>
      <div className="checkout">
        <ul className="lines">
          {quote?.lines.map((l) => (
            <li key={l.offerId}>
              <Cover small name="" hue={l.hue} id={l.offerId} />
              <div className="grow"><Link to={`/product/${l.slug}`}><b>{l.name}</b></Link><small>{l.platform} · {l.region} · sold by {l.seller}</small>
                {l.quantity > l.stock && <small className="bad">{l.stock === 0 ? "Sold out. Remove it to continue." : `Only ${l.stock} left. Lower the quantity.`}</small>}</div>
              <select aria-label={`Quantity of ${l.name}`} value={cart.find((i) => i.offerId === l.offerId)?.quantity ?? l.quantity} onChange={(e) => setQuantity(l.offerId, Number(e.target.value))}>
                {Array.from({ length: MAX_QUANTITY }, (_, i) => <option key={i}>{i + 1}</option>)}
              </select>
              <strong>{money(l.unitCents * l.quantity)}</strong>
              <button className="link" onClick={() => setQuantity(l.offerId, 0)} aria-label={`Remove ${l.name}`}>Remove</button>
            </li>
          ))}
        </ul>
        <aside className="buy">
          <h2>Payment</h2>
          <p className="muted">This is a simulation, so no card details are needed. Choose what should happen:</p>
          <label className="choice"><input type="radio" name="pay" checked={method === "test-ok"} onChange={() => setMethod("test-ok")} />Test payment that succeeds</label>
          <label className="choice"><input type="radio" name="pay" checked={method === "test-declined"} onChange={() => setMethod("test-declined")} />Test payment that is declined</label>
          <p className="total"><span>Total</span><span className="price">{quote ? money(quote.totalCents) : "…"}</span></p>
          {error && <Notice>{error}</Notice>}
          {user === null ? <><Link className="button" to="/login?next=/cart">Log in to pay</Link><p className="muted">New here? <Link to="/register?next=/cart">Create an account</Link>. Your cart is kept.</p></>
            : <button className="button" onClick={pay} disabled={paying || !user || !upToDate || !!short}>{paying ? "Paying…" : "Pay (simulated)"}</button>}
        </aside>
      </div>
    </main>
  );
}
