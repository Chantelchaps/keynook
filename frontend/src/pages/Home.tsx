import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { useApi, type Block, type Card } from "../api";
import { CardSkeletons, Notice, ProductCard } from "../components";

/** The page knows nothing about its content: it asks for the list of blocks and draws them. */
export default function Home() {
  const { data, error, retry } = useApi<{ items: Block[] }>("/api/content/home");
  if (error) return <main className="wrap"><Notice retry={retry}>{error}</Notice></main>;
  return <main>{data?.items.map((b) => <HomeBlock key={b.id} block={b} />)}</main>;
}

/** Each block loads its own data, so one failing service never breaks the others. */
function HomeBlock({ block }: { block: Block }) {
  const { data, error, retry } = useApi<any>(block.endpoint);
  if (error) return <section className="wrap"><Notice retry={retry}>{block.title || "This section"} could not be loaded.</Notice></section>;
  switch (block.kind) {
    case "banner": return <Banner items={data?.items ?? []} />;
    case "shortcuts": return <Shortcuts items={data?.items ?? []} />;
    case "deals":
    case "products": return <Products block={block} items={data?.items} endsAt={data?.endsAt} />;
    default: return null; // a block type this version does not know yet
  }
}

function Banner({ items }: { items: { title: string; subtitle: string; cta: string; link: string; hue: string }[] }) {
  return (
    <div className="banners">
      {items.map((b, i) => (
        <Link key={b.title} to={b.link} className="banner" style={{ background: `linear-gradient(120deg, hsl(${b.hue} 85% ${i ? 38 : 34}%), hsl(${+b.hue + 45} 75% 22%))` }}>
          {i === 0 ? <h1>{b.title}</h1> : <h2>{b.title}</h2>}
          <p>{b.subtitle}</p>
          <span className={i ? "text-link" : "button"}>{b.cta}</span>
        </Link>
      ))}
    </div>
  );
}

function Shortcuts({ items }: { items: { label: string; icon: string; link: string }[] }) {
  return <nav className="shortcuts wrap" aria-label="Categories">{items.map((s) => <Link key={s.label} to={s.link}><span aria-hidden="true">{s.icon}</span>{s.label}</Link>)}</nav>;
}

function Products({ block, items, endsAt }: { block: Block; items?: Card[]; endsAt?: string }) {
  return (
    <section className="wrap">
      <div className="section-head">
        <h2>{block.title}</h2>
        {endsAt && <Countdown to={endsAt} />}
        {block.link && <Link to={block.link} className="text-link" aria-label={`Show all: ${block.title}`}>Show all</Link>}
      </div>
      <div className="row">{items ? items.map((p) => <ProductCard key={p.id} p={p} />) : <CardSkeletons />}</div>
    </section>
  );
}

function Countdown({ to }: { to: string }) {
  const [now, setNow] = useState(Date.now());
  useEffect(() => { const t = setInterval(() => setNow(Date.now()), 1000); return () => clearInterval(t); }, []);
  const s = Math.max(0, Math.floor((Date.parse(to) - now) / 1000));
  const parts = [Math.floor(s / 3600), Math.floor(s / 60) % 60, s % 60].map((n) => String(n).padStart(2, "0"));
  return <span className="countdown" role="timer">Ends in {parts.map((p, i) => <b key={i}>{p}</b>)}</span>;
}
