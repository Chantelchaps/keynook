import { useState } from "react";
import { useSearchParams } from "react-router-dom";
import { useApi, type StoreResult } from "../api";
import { CardSkeletons, Notice, ProductCard } from "../components";

const titles: Record<string, string> = { type: "Product type", platform: "Platform", region: "Region", genre: "Genre" };
const sorts = [["", "Recommended"], ["popular", "Most popular"], ["price_asc", "Price: low to high"], ["price_desc", "Price: high to low"], ["discount", "Biggest discount"], ["newest", "Newest"], ["name", "Name"]];

/** Every filter is stored in the web address, so results can be shared and the Back button works. */
export default function Store() {
  const [params, setParams] = useSearchParams();
  const { data, error, loading, retry } = useApi<StoreResult>(`/api/catalog/products?${params}`);
  const q = params.get("q");
  const filtered = [...params.keys()].some((k) => k in titles || k.endsWith("Price"));

  const change = (edit: (p: URLSearchParams) => void) => {
    const next = new URLSearchParams(params);
    next.delete("page"); // a new filter starts again from page 1
    edit(next);
    setParams(next);
  };
  const toggle = (facet: string, value: string) => change((p) => p.has(facet, value) ? p.delete(facet, value) : p.append(facet, value));
  const clear = () => change((p) => [...Object.keys(titles), "minPrice", "maxPrice"].forEach((k) => p.delete(k)));
  const pages = data ? Math.ceil(data.total / data.pageSize) : 0;
  const goTo = (n: number) => { change((p) => p.set("page", String(n))); window.scrollTo(0, 0); };

  return (
    <main className="wrap store">
      <details className="filters" open={window.innerWidth > 800}>
        <summary>Filters</summary>
        {filtered && <button className="link" onClick={clear}>Clear filters</button>}
        <PriceFilter key={`${params.get("minPrice")}-${params.get("maxPrice")}`} params={params} change={change} />
        {Object.entries(titles).map(([facet, title]) => (
          <fieldset key={facet}>
            <legend>{title}</legend>
            {data?.facets[facet]?.map((f) => (
              <label key={f.value}>
                <input type="checkbox" checked={params.has(facet, f.value)} onChange={() => toggle(facet, f.value)} />
                {f.value}<span className="muted">{f.count}</span>
              </label>
            ))}
          </fieldset>
        ))}
      </details>
      <div>
        <div className="store-head">
          <div>
            <h1>{q ? <>Results for “{q}”</> : "All products"}</h1>
            <p className="muted" aria-live="polite">{data ? `${data.total} ${data.total === 1 ? "product" : "products"}` : "Loading"}</p>
          </div>
          <label className="sort">Sort by
            <select value={params.get("sort") ?? ""} onChange={(e) => change((p) => e.target.value ? p.set("sort", e.target.value) : p.delete("sort"))}>
              {sorts.map(([v, label]) => <option key={v} value={v}>{label}</option>)}
            </select>
          </label>
        </div>
        {error && <Notice retry={retry}>{error}</Notice>}
        {data?.total === 0 && <div className="notice"><p>No products match. Try another spelling or remove a filter.</p>{filtered && <button className="button ghost" onClick={clear}>Clear filters</button>}</div>}
        <div className={loading && data ? "grid dim" : "grid"}>
          {data ? data.items.map((p) => <ProductCard key={p.id} p={p} />) : loading && <CardSkeletons n={8} />}
        </div>
        {data && pages > 1 && (
          <nav className="pages" aria-label="Pages">
            {Array.from({ length: pages }, (_, i) => i + 1).map((n) => <button key={n} aria-current={n === data.page ? "page" : undefined} onClick={() => goTo(n)}>{n}</button>)}
          </nav>
        )}
      </div>
    </main>
  );
}

function PriceFilter({ params, change }: { params: URLSearchParams; change: (edit: (p: URLSearchParams) => void) => void }) {
  const euros = (key: string) => (params.has(key) ? String(Number(params.get(key)) / 100) : "");
  const [min, setMin] = useState(euros("minPrice"));
  const [max, setMax] = useState(euros("maxPrice"));
  return (
    <form className="price-filter" onSubmit={(e) => {
      e.preventDefault();
      change((p) => [["minPrice", min], ["maxPrice", max]].forEach(([k, v]) => v ? p.set(k, String(Math.round(Number(v) * 100))) : p.delete(k)));
    }}>
      <fieldset>
        <legend>Price (€)</legend>
        <input type="number" min="0" step="0.01" placeholder="Min" aria-label="Lowest price" value={min} onChange={(e) => setMin(e.target.value)} />
        <input type="number" min="0" step="0.01" placeholder="Max" aria-label="Highest price" value={max} onChange={(e) => setMax(e.target.value)} />
        <button className="button ghost">Apply</button>
      </fieldset>
    </form>
  );
}
