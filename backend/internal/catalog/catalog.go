// Package catalog answers "what is for sale?": store list, filters, search, product page.
package catalog

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"keynook/internal/httpx"

	"github.com/lib/pq"
)

type Service struct{ DB *sql.DB }

// Card is the small product tile used all over the site.
type Card struct {
	ID         int64  `json:"id"`
	Slug       string `json:"slug"`
	Name       string `json:"name"`
	Platform   string `json:"platform"`
	Type       string `json:"type"`
	Region     string `json:"region"`
	Genre      string `json:"genre"`
	Hue        int    `json:"hue"`
	ListCents  int    `json:"listCents"`
	MinCents   *int   `json:"minCents"` // null = out of stock
	OfferCount int    `json:"offerCount"`
}

const cardColumns = `id, slug, name, platform, type, region, genre, cover_hue, list_cents, min_cents, offer_count`

func (c *Card) fields() []any {
	return []any{&c.ID, &c.Slug, &c.Name, &c.Platform, &c.Type, &c.Region, &c.Genre, &c.Hue, &c.ListCents, &c.MinCents, &c.OfferCount}
}

func (s *Service) Routes(mux *http.ServeMux) {
	mux.Handle("GET /api/catalog/products", httpx.Handler(s.list))
	mux.Handle("GET /api/catalog/products/{slug}", httpx.Handler(s.product))
	mux.Handle("GET /api/catalog/suggest", httpx.Handler(s.suggest))
}

// ---------- Building the WHERE clause ----------

// facets are the tick-box filters: URL parameter = column name.
// Column names come only from this list, never from the visitor (no SQL injection).
var facets = []string{"type", "platform", "region", "genre"}

type query struct {
	where []string
	args  []any
}

// add appends a condition; "?" becomes the next numbered parameter ($1, $2...).
func (q *query) add(condition string, value any) {
	q.args = append(q.args, value)
	q.where = append(q.where, strings.ReplaceAll(condition, "?", fmt.Sprintf("$%d", len(q.args))))
}

func (q *query) sql() string {
	if len(q.where) == 0 {
		return ""
	}
	return " WHERE " + strings.Join(q.where, " AND ")
}

// searchCondition: EVERY word typed must match the product, in one of two ways:
//  1. the product text contains it ("mine" -> Minecraft)       = partial names
//  2. it is similar enough by trigrams ("minecarft")           = typos
//
// Words of 1-3 letters must match exactly, otherwise "gta" would match nonsense.
const searchCondition = `NOT EXISTS (
	SELECT 1 FROM unnest(?::text[]) AS word
	WHERE strpos(search_text, word) = 0
	  AND (length(word) <= 3 OR word_similarity(word, search_text) < 0.4))`

func words(q string) []string {
	if len(q) > 100 {
		q = q[:100]
	}
	return strings.Fields(strings.ToLower(strings.ToValidUTF8(q, "")))
}

// build turns URL parameters into SQL conditions. `skip` leaves one facet out (see facetCounts).
func build(v url.Values, skip string) query {
	var q query
	if w := words(v.Get("q")); len(w) > 0 {
		q.add(searchCondition, pq.Array(w))
	}
	for _, f := range facets {
		if f != skip && len(v[f]) > 0 {
			q.add(f+" = ANY(?)", pq.Array(v[f]))
		}
	}
	if n, err := strconv.Atoi(v.Get("minPrice")); err == nil {
		q.add("min_cents >= ?", n)
	}
	if n, err := strconv.Atoi(v.Get("maxPrice")); err == nil {
		q.add("min_cents <= ?", n)
	}
	return q
}

var sorts = map[string]string{
	"popular":    "(SELECT units_sold FROM sales.product_stats s WHERE s.product_id = id) DESC NULLS LAST",
	"price_asc":  "min_cents ASC NULLS LAST",
	"price_desc": "min_cents DESC NULLS LAST",
	"discount":   "min_cents::float / list_cents ASC NULLS LAST",
	"newest":     "release_year DESC",
	"name":       "name ASC",
}

// ---------- Handlers ----------

type facetValue struct {
	Value string `json:"value"`
	Count int    `json:"count"`
}

func (s *Service) list(w http.ResponseWriter, r *http.Request) error {
	v := r.URL.Query()
	q := build(v, "")

	var total int
	if err := s.DB.QueryRowContext(r.Context(), `SELECT count(*) FROM catalog.product_cards`+q.sql(), q.args...).Scan(&total); err != nil {
		return err
	}

	order, ok := sorts[v.Get("sort")]
	if !ok {
		order = sorts["popular"]
		if text := strings.Join(words(v.Get("q")), " "); text != "" {
			// Best match first; popularity breaks ties.
			q.args = append(q.args, text)
			order = fmt.Sprintf("word_similarity($%d, search_text) DESC, ", len(q.args)) + order
		}
	}
	size := clamp(v.Get("pageSize"), 20, 1, 50)
	page := clamp(v.Get("page"), 1, 1, 1000)
	items, err := s.cards(r.Context(), q.sql()+fmt.Sprintf(" ORDER BY %s, id LIMIT %d OFFSET %d", order, size, (page-1)*size), q.args...)
	if err != nil {
		return err
	}
	counts, err := s.facetCounts(r.Context(), v)
	if err != nil {
		return err
	}
	return httpx.JSON(w, map[string]any{"items": items, "total": total, "page": page, "pageSize": size, "facets": counts})
}

// facetCounts gives the number beside each tick box. While counting platforms we ignore
// the platform filter itself, so the visitor can still see and add other platforms.
func (s *Service) facetCounts(ctx context.Context, v url.Values) (map[string][]facetValue, error) {
	out := map[string][]facetValue{}
	for _, f := range facets {
		q := build(v, f)
		rows, err := s.DB.QueryContext(ctx, `SELECT `+f+`, count(*) FROM catalog.product_cards`+q.sql()+` GROUP BY 1 ORDER BY 2 DESC, 1`, q.args...)
		if err != nil {
			return nil, err
		}
		out[f] = []facetValue{}
		for rows.Next() {
			var fv facetValue
			if err := rows.Scan(&fv.Value, &fv.Count); err != nil {
				rows.Close()
				return nil, err
			}
			out[f] = append(out[f], fv)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// suggest powers the dropdown under the search box: the 6 best matches.
func (s *Service) suggest(w http.ResponseWriter, r *http.Request) error {
	ws := words(r.URL.Query().Get("q"))
	if len(ws) == 0 {
		return httpx.JSON(w, map[string]any{"items": []Card{}})
	}
	var q query
	q.add(searchCondition, pq.Array(ws))
	q.args = append(q.args, strings.Join(ws, " "))
	items, err := s.cards(r.Context(), q.sql()+" ORDER BY word_similarity($2, search_text) DESC, "+sorts["popular"]+", id LIMIT 6", q.args...)
	if err != nil {
		return err
	}
	return httpx.JSON(w, map[string]any{"items": items})
}

type offer struct {
	ID          int64   `json:"id"`
	Seller      string  `json:"seller"`
	Rating      float64 `json:"rating"`
	SellerSales int     `json:"sellerSales"`
	PriceCents  int     `json:"priceCents"`
	Stock       int     `json:"stock"`
}

func (s *Service) product(w http.ResponseWriter, r *http.Request) error {
	var p struct {
		Card
		Description string  `json:"description"`
		ReleaseYear int     `json:"releaseYear"`
		Offers      []offer `json:"offers"`
	}
	err := s.DB.QueryRowContext(r.Context(), `SELECT `+cardColumns+`, description, release_year FROM catalog.product_cards WHERE slug = $1`, r.PathValue("slug")).
		Scan(append(p.fields(), &p.Description, &p.ReleaseYear)...)
	if errors.Is(err, sql.ErrNoRows) {
		return httpx.Fail(http.StatusNotFound, "We could not find that product.")
	}
	if err != nil {
		return err
	}
	rows, err := s.DB.QueryContext(r.Context(), `
		SELECT o.id, s.name, s.rating_percent, s.sales_count, o.price_cents,
		       (SELECT count(*) FROM market.keys k WHERE k.offer_id = o.id AND k.order_item_id IS NULL)
		FROM market.offers o JOIN market.sellers s ON s.id = o.seller_id
		WHERE o.product_id = $1 ORDER BY o.price_cents, o.id`, p.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	p.Offers = []offer{}
	for rows.Next() {
		var o offer
		if err := rows.Scan(&o.ID, &o.Seller, &o.Rating, &o.SellerSales, &o.PriceCents, &o.Stock); err != nil {
			return err
		}
		p.Offers = append(p.Offers, o)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	return httpx.JSON(w, p)
}

// ---------- Used by other services ----------

// ByIDs returns cards in exactly the order of ids. The deals and sales services only store
// product ids; they ask the catalog for names and prices so those never go out of date.
func (s *Service) ByIDs(ctx context.Context, ids []int64) ([]Card, error) {
	return s.cards(ctx, ` WHERE id = ANY($1) ORDER BY array_position($1::bigint[], id)`, pq.Array(ids))
}

func (s *Service) cards(ctx context.Context, rest string, args ...any) ([]Card, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT `+cardColumns+` FROM catalog.product_cards`+rest, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Card{}
	for rows.Next() {
		var c Card
		if err := rows.Scan(c.fields()...); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func clamp(s string, fallback, low, high int) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		return fallback
	}
	return min(max(n, low), high)
}
