import { useEffect, useRef, useState, type ReactNode } from "react";
import { Link, useNavigate, useSearchParams } from "react-router-dom";
import { api, money, type Card } from "./api";
import { useShop } from "./state";

/** Original cover art drawn from the product's colour and id, so we use nobody's artwork. */
export function Cover({ name, hue, id, small }: { name: string; hue: number; id: number; small?: boolean }) {
  const shapes = [
    <><circle cx="75" cy="30" r="34" /><circle cx="75" cy="30" r="20" /><circle cx="75" cy="30" r="8" /></>,
    <><path d="M0 70 40 10 80 70Z" /><path d="M35 80 70 28 110 80Z" /></>,
    <><path d="M-10 60 60-10H80L-10 80Z" /><path d="M10 80 100-10h20L30 80Z" /></>,
    <><rect x="12" y="10" width="32" height="32" /><rect x="50" y="28" width="38" height="38" /><rect x="30" y="50" width="16" height="16" /></>,
    <><path d="M0 50q25-30 50 0t50 0v60H0Z" /><path d="M0 66q25-30 50 0t50 0v60H0Z" /></>,
  ];
  return (
    <div className={small ? "cover small" : "cover"} aria-hidden="true"
      style={{ background: `linear-gradient(160deg, hsl(${hue} 75% 52%), hsl(${(hue + 50) % 360} 70% 24%))` }}>
      <svg viewBox="0 0 100 133" preserveAspectRatio="xMidYMid slice" fill={`hsl(${(hue + 25) % 360} 95% 75% / .28)`}>{shapes[id % shapes.length]}</svg>
      {!small && <span>{name}</span>}
    </div>
  );
}

export function ProductCard({ p }: { p: Card }) {
  const off = p.minCents === null ? 0 : Math.round((1 - p.minCents / p.listCents) * 100);
  return (
    <Link to={`/product/${p.slug}`} className="card">
      <Cover name={p.name} hue={p.hue} id={p.id} />
      <div className="platform">{p.platform}</div>
      <div className="card-body">
        <h3>{p.type === "DLC" && <span className="tag">DLC</span>}{p.name}</h3>
        <p className="region">{p.region}</p>
        {p.minCents === null ? <p className="muted push">Out of stock</p> : (
          <div className="push">
            <p className="muted">From {off > 0 && <><s>{money(p.listCents)}</s> <b className="off">-{off}%</b></>}</p>
            <p className="price">{money(p.minCents)}</p>
            <p className="muted">{p.offerCount} {p.offerCount === 1 ? "offer" : "offers"}</p>
          </div>
        )}
      </div>
    </Link>
  );
}

export function Notice({ children, retry }: { children: ReactNode; retry?: () => void }) {
  return <div className="notice" role="alert"><p>{children}</p>{retry && <button className="button ghost" onClick={retry}>Try again</button>}</div>;
}

export const CardSkeletons = ({ n = 5 }: { n?: number }) => <>{Array.from({ length: n }, (_, i) => <div key={i} className="card skeleton" />)}</>;

function SearchBox() {
  const [params] = useSearchParams();
  const inUrl = params.get("q") ?? "";
  const [text, setText] = useState(inUrl);
  const [found, setFound] = useState<{ q: string; items: Card[] }>();
  const [open, setOpen] = useState(false);
  const [active, setActive] = useState(-1);
  const box = useRef<HTMLFormElement>(null);
  const navigate = useNavigate();
  const q = text.trim();

  useEffect(() => setText(inUrl), [inUrl]);

  // Wait 200 ms after the last key press, then ask the server for suggestions.
  useEffect(() => {
    setActive(-1);
    if (q.length < 2) return setFound(undefined);
    const control = new AbortController();
    const timer = setTimeout(() => {
      api<{ items: Card[] }>(`/api/catalog/suggest?q=${encodeURIComponent(q)}`, { signal: control.signal })
        .then((r) => setFound({ q, items: r.items })).catch(() => {});
    }, 200);
    return () => { clearTimeout(timer); control.abort(); };
  }, [q]);

  const go = (to: string) => { setOpen(false); (document.activeElement as HTMLElement)?.blur(); navigate(to); };
  const items = found?.items ?? [];
  const showing = open && q.length >= 2 && !!found;

  return (
    <form ref={box} className="search" role="search"
      onSubmit={(e) => { e.preventDefault(); go(active >= 0 && items[active] ? `/product/${items[active].slug}` : q ? `/store?q=${encodeURIComponent(q)}` : "/store"); }}
      onBlur={(e) => { if (!box.current?.contains(e.relatedTarget)) setOpen(false); }}>
      <svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="10.5" cy="10.5" r="7" /><path d="m16 16 6 6" /></svg>
      <input value={text} placeholder="Search for games, gift cards and more" aria-label="Search products" autoComplete="off"
        role="combobox" aria-expanded={showing} aria-controls="suggestions" aria-activedescendant={active >= 0 ? `s${active}` : undefined}
        onChange={(e) => { setText(e.target.value); setOpen(true); }} onFocus={() => setOpen(true)}
        onKeyDown={(e) => {
          if (e.key === "Escape") setOpen(false);
          if (!showing || !items.length) return;
          if (e.key === "ArrowDown") { e.preventDefault(); setActive((active + 1) % items.length); }
          if (e.key === "ArrowUp") { e.preventDefault(); setActive((active <= 0 ? items.length : active) - 1); }
        }} />
      {showing && (
        <div className="suggestions" id="suggestions" role="listbox" aria-label="Suggestions">
          {items.length === 0 && <p>Nothing found for “{found.q}”. Try fewer or shorter words.</p>}
          {items.map((p, i) => (
            <Link key={p.id} id={`s${i}`} role="option" aria-selected={i === active} className={i === active ? "active" : ""} to={`/product/${p.slug}`} onClick={() => setOpen(false)}>
              <Cover small name="" hue={p.hue} id={p.id} />
              <span><b>{p.name}</b><small>{p.platform} · {p.region}</small></span>
              {p.minCents !== null && <strong>{money(p.minCents)}</strong>}
            </Link>
          ))}
        </div>
      )}
    </form>
  );
}

export function Header() {
  const { user, setUser, cart } = useShop();
  const count = cart.reduce((n, i) => n + i.quantity, 0);
  const navigate = useNavigate();
  const logout = () => api("/api/auth/logout", { method: "POST" }).then(() => { setUser(null); navigate("/"); }).catch(() => {});
  return (
    <header>
      <p className="demo">Demo project for an internship application. Not affiliated with Eneba. Keys and payments are fake.</p>
      <div className="top wrap">
        <Link to="/" className="logo" aria-label="KeyNook home">
          <svg viewBox="0 0 40 32" aria-hidden="true"><circle cx="12" cy="16" r="8" /><path d="M20 16h18M31 16v8M37 16v6" /></svg>keynook
        </Link>
        <SearchBox />
        <nav className="account" aria-label="Account">
          <Link to="/cart" aria-label={`Cart, ${count} items`} className="cart">
            <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M1 3h4l3 12h11l3-9H6" /><circle cx="9" cy="20" r="1.5" /><circle cx="18" cy="20" r="1.5" /></svg>
            {count > 0 && <b>{count}</b>}
          </Link>
          {user ? <><Link to="/orders">Orders</Link><button className="link" onClick={logout}>Log out</button></>
            : user === null && <><Link to="/login">Log in</Link><Link to="/register" className="wide">Register</Link></>}
        </nav>
      </div>
      <nav className="menu" aria-label="Main">
        <div className="wrap">
          <Link to="/store">All products</Link>
          <Link to="/store?type=Game">Games</Link>
          <Link to="/store?type=Gift+card">Gift cards</Link>
          <Link to="/store?platform=PlayStation">PlayStation</Link>
          <Link to="/store?platform=Xbox">Xbox</Link>
          <Link to="/store?sort=discount" className="hot">Biggest discounts</Link>
        </div>
      </nav>
    </header>
  );
}
