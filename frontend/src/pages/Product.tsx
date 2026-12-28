import { useState } from "react";
import { Link, useNavigate, useParams } from "react-router-dom";
import { money, useApi, type Offer, type Product as ProductData } from "../api";
import { Cover, Notice } from "../components";
import { useShop } from "../state";

export default function Product() {
  const { slug } = useParams();
  const { data: p, error, retry } = useApi<ProductData>(`/api/catalog/products/${slug}`);
  const { addToCart } = useShop();
  const navigate = useNavigate();
  const [sort, setSort] = useState<"price" | "rating">("price");
  const [added, setAdded] = useState<number>();

  if (error) return <main className="wrap"><Notice retry={retry}>{error}</Notice><Link className="text-link" to="/store">Back to the store</Link></main>;
  if (!p || p.slug !== slug) return <main className="wrap"><p className="muted">Loading</p></main>;

  const offers = p.offers.filter((o) => o.stock > 0)
    .sort((a, b) => (sort === "price" ? a.priceCents - b.priceCents : b.rating - a.rating));
  const best = p.offers.find((o) => o.stock > 0); // the server sorts offers by price
  const add = (o: Offer) => { addToCart(o.id); setAdded(o.id); };

  return (
    <main className="wrap">
      <div className="product">
        <Cover name={p.name} hue={p.hue} id={p.id} />
        <div>
          <h1>{p.name}</h1>
          <p className="chips"><span>{p.platform}</span><span>{p.type}</span><span>{p.genre}</span></p>
          <p className="lead">{p.description}</p>
          <dl>
            <dt>Activates in</dt><dd className="region">{p.region}</dd>
            <dt>Delivery</dt><dd>Instant digital key</dd>
            {p.type !== "Gift card" && p.type !== "Subscription" && <><dt>Released</dt><dd>{p.releaseYear}</dd></>}
          </dl>
        </div>
        <aside className="buy">
          {best ? <>
            <p className="muted">Lowest price, sold by {best.seller}</p>
            <p className="price">{money(best.priceCents)}</p>
            {best.priceCents < p.listCents && <p className="muted"><s>{money(p.listCents)}</s> <b className="off">-{Math.round((1 - best.priceCents / p.listCents) * 100)}%</b></p>}
            <button className="button" onClick={() => { addToCart(best.id); navigate("/cart"); }}>Buy now</button>
            <button className="button ghost" onClick={() => add(best)}>Add to cart</button>
          </> : <p>Out of stock. Please check back later.</p>}
          <p aria-live="polite" className="ok">{added && <>Added to your cart. <Link to="/cart">View cart</Link></>}</p>
        </aside>
      </div>
      {offers.length > 0 && <section>
        <div className="section-head">
          <h2>{offers.length} {offers.length === 1 ? "offer" : "offers"} from sellers</h2>
          <label className="sort">Sort by
            <select value={sort} onChange={(e) => setSort(e.target.value as "price" | "rating")}><option value="price">Lowest price</option><option value="rating">Best rating</option></select>
          </label>
        </div>
        <ul className="offers">
          {offers.map((o) => (
            <li key={o.id}>
              <div><b>{o.seller}</b>{o.id === best?.id && <span className="tag">Lowest price</span>}
                <small>{o.rating}% positive · {o.sellerSales.toLocaleString("en")} sales</small></div>
              <span className="muted">{o.stock <= 5 ? `Only ${o.stock} left` : "In stock"}</span>
              <strong>{money(o.priceCents)}</strong>
              <button className="button ghost" onClick={() => add(o)} aria-label={`Add offer from ${o.seller} to cart`}>{added === o.id ? "Added" : "Add to cart"}</button>
            </li>
          ))}
        </ul>
      </section>}
    </main>
  );
}
