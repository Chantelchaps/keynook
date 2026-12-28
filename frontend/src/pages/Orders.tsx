import { useState } from "react";
import { Link, Navigate, useLocation, useParams } from "react-router-dom";
import { money, useApi, type Order } from "../api";
import { Notice } from "../components";
import { useShop } from "../state";

const date = (s: string) => new Date(s).toLocaleString("en-IE", { dateStyle: "medium", timeStyle: "short" });

/** Pages for signed-in users only. The server checks this too; here it is only for convenience. */
function useMember() {
  const { user } = useShop();
  const { pathname } = useLocation();
  return { user, toLogin: user === null ? <Navigate to={`/login?next=${encodeURIComponent(pathname)}`} replace /> : null };
}

export function Orders() {
  const { user, toLogin } = useMember();
  const { data, error, retry } = useApi<{ items: Order[] }>(user ? "/api/orders" : null);
  if (toLogin) return toLogin;
  return (
    <main className="wrap">
      <h1>Your orders</h1>
      {error && <Notice retry={retry}>{error}</Notice>}
      {data?.items.length === 0 && <div className="notice"><p>No orders yet. Your keys will appear here after you buy something.</p><Link className="button" to="/store">Browse the store</Link></div>}
      <ul className="lines">
        {data?.items.map((o) => (
          <li key={o.id}>
            <div className="grow"><Link to={`/orders/${o.id}`}><b>Order #{o.id}</b></Link><small>{date(o.createdAt)}</small><span>{o.summary}</span></div>
            <strong>{money(o.totalCents)}</strong>
            <Link className="button ghost" to={`/orders/${o.id}`} aria-label={`View keys of order ${o.id}`}>View keys</Link>
          </li>
        ))}
      </ul>
    </main>
  );
}

export function OrderPage() {
  const { id } = useParams();
  const { user, toLogin } = useMember();
  const justBought = useLocation().state?.justBought;
  const { data: o, error, retry } = useApi<Order>(user ? `/api/orders/${id}` : null);
  if (toLogin) return toLogin;
  if (error) return <main className="wrap"><Notice retry={retry}>{error}</Notice></main>;
  if (!o) return <main className="wrap"><p className="muted">Loading</p></main>;
  return (
    <main className="wrap">
      <h1>{justBought ? "Payment complete. Here are your keys." : `Order #${o.id}`}</h1>
      <p className="muted">Order #{o.id} · {date(o.createdAt)} · {money(o.totalCents)}</p>
      <ul className="lines">
        {o.items?.map((i, n) => (
          <li key={n} className="stack">
            <div><Link to={`/product/${i.slug}`}><b>{i.name}</b></Link><small>Sold by {i.seller} · {i.quantity} × {money(i.unitCents)}</small></div>
            {i.keys.map((k) => <Key key={k} code={k} />)}
          </li>
        ))}
      </ul>
      <Link className="text-link" to="/orders">All orders</Link>
    </main>
  );
}

function Key({ code }: { code: string }) {
  const [copied, setCopied] = useState(false);
  return (
    <div className="key"><code>{code}</code>
      <button className="button ghost" onClick={() => navigator.clipboard.writeText(code).then(() => setCopied(true)).catch(() => {})}>{copied ? "Copied" : "Copy"}</button>
    </div>
  );
}
