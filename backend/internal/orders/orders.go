// Package orders handles the cart quote, checkout and order history.
package orders

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"time"

	"keynook/internal/auth"
	"keynook/internal/httpx"
	"keynook/internal/sales"

	"github.com/lib/pq"
)

const maxQuantity = 5 // per offer
const maxLines = 20   // different offers in one cart

type Service struct {
	DB       *sql.DB
	Auth     *auth.Service
	Payments Payments
}

func (s *Service) Routes(mux *http.ServeMux) {
	mux.Handle("POST /api/cart/quote", httpx.Handler(s.quote))
	mux.Handle("POST /api/checkout", s.Auth.Require(s.checkout))
	mux.Handle("GET /api/orders", s.Auth.Require(s.history))
	mux.Handle("GET /api/orders/{id}", s.Auth.Require(s.detail))
}

// The browser cart holds only offer ids and quantities. Prices always come from the server.
type cartItem struct {
	OfferID  int64 `json:"offerId"`
	Quantity int   `json:"quantity"`
}

type line struct {
	OfferID   int64  `json:"offerId"`
	Quantity  int    `json:"quantity"`
	UnitCents int    `json:"unitCents"`
	Stock     int    `json:"stock"`
	Seller    string `json:"seller"`
	Name      string `json:"name"`
	Slug      string `json:"slug"`
	Platform  string `json:"platform"`
	Region    string `json:"region"`
	Hue       int    `json:"hue"`
	productID int64
}

type querier interface {
	QueryContext(ctx context.Context, q string, args ...any) (*sql.Rows, error)
}

func validate(items []cartItem) error {
	if len(items) > maxLines {
		return httpx.Fail(http.StatusBadRequest, "That is too many different products for one cart.")
	}
	seen := map[int64]bool{}
	for _, i := range items {
		if i.Quantity < 1 || i.Quantity > maxQuantity || seen[i.OfferID] {
			return httpx.Fail(http.StatusBadRequest, fmt.Sprintf("Choose between 1 and %d of each offer.", maxQuantity))
		}
		seen[i.OfferID] = true
	}
	return nil
}

// price looks up current prices. The result is sorted by offer id, so every checkout
// touches rows in the same order and two checkouts cannot deadlock.
func price(ctx context.Context, db querier, items []cartItem) ([]line, int, error) {
	quantity := map[int64]int{}
	ids := []int64{}
	for _, i := range items {
		quantity[i.OfferID] = i.Quantity
		ids = append(ids, i.OfferID)
	}
	rows, err := db.QueryContext(ctx, `
		SELECT o.id, o.price_cents, s.name, p.id, p.name, p.slug, p.platform, p.region, p.cover_hue,
		       (SELECT count(*) FROM market.keys k WHERE k.offer_id = o.id AND k.order_item_id IS NULL)
		FROM market.offers o
		JOIN market.sellers s ON s.id = o.seller_id
		JOIN catalog.products p ON p.id = o.product_id
		WHERE o.id = ANY($1)`, pq.Array(ids))
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	lines, total := []line{}, 0
	for rows.Next() {
		var l line
		if err := rows.Scan(&l.OfferID, &l.UnitCents, &l.Seller, &l.productID, &l.Name, &l.Slug, &l.Platform, &l.Region, &l.Hue, &l.Stock); err != nil {
			return nil, 0, err
		}
		l.Quantity = quantity[l.OfferID]
		total += l.UnitCents * l.Quantity
		lines = append(lines, l)
	}
	sort.Slice(lines, func(a, b int) bool { return lines[a].OfferID < lines[b].OfferID })
	return lines, total, rows.Err()
}

func (s *Service) quote(w http.ResponseWriter, r *http.Request) error {
	var body struct{ Items []cartItem }
	if err := httpx.Decode(w, r, &body); err != nil {
		return err
	}
	if err := validate(body.Items); err != nil {
		return err
	}
	lines, total, err := price(r.Context(), s.DB, body.Items)
	if err != nil {
		return err
	}
	return httpx.JSON(w, map[string]any{"lines": lines, "totalCents": total})
}

type checkoutRequest struct {
	Items              []cartItem
	PaymentMethod      string
	ExpectedTotalCents int    // the total the buyer saw on screen
	IdempotencyKey     string // the same for every retry of the same purchase
}

func (s *Service) checkout(w http.ResponseWriter, r *http.Request, u auth.User) error {
	var req checkoutRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		return err
	}
	id, err := s.Buy(r.Context(), u.ID, req)
	if err != nil {
		return err
	}
	return httpx.JSON(w, map[string]int64{"orderId": id})
}

// Buy does everything in ONE database transaction: either the buyer is charged and gets every
// key, or nothing changes at all.
func (s *Service) Buy(ctx context.Context, userID int64, req checkoutRequest) (int64, error) {
	if len(req.Items) == 0 {
		return 0, httpx.Fail(http.StatusBadRequest, "Your cart is empty.")
	}
	if err := validate(req.Items); err != nil {
		return 0, err
	}
	if len(req.IdempotencyKey) < 16 || len(req.IdempotencyKey) > 100 {
		return 0, httpx.Fail(http.StatusBadRequest, "Missing idempotency key.")
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback() // does nothing after a successful Commit

	// 1. Claim this purchase. A repeated request waits here for the first one to finish,
	//    then finds the existing order and returns it instead of buying again.
	var orderID int64
	err = tx.QueryRowContext(ctx, `
		INSERT INTO orders.orders(user_id, total_cents, payment_ref, idempotency_key) VALUES ($1, 0, '', $2)
		ON CONFLICT (user_id, idempotency_key) DO NOTHING RETURNING id`, userID, req.IdempotencyKey).Scan(&orderID)
	if errors.Is(err, sql.ErrNoRows) {
		err = tx.QueryRowContext(ctx, `SELECT id FROM orders.orders WHERE user_id = $1 AND idempotency_key = $2`, userID, req.IdempotencyKey).Scan(&orderID)
		return orderID, err
	}
	if err != nil {
		return 0, err
	}

	// 2. Price the cart on the server and check it matches what the buyer saw.
	lines, total, err := price(ctx, tx, req.Items)
	if err != nil {
		return 0, err
	}
	if len(lines) != len(req.Items) {
		return 0, httpx.Fail(http.StatusConflict, "An offer in your cart no longer exists. Please review your cart.")
	}
	if total != req.ExpectedTotalCents {
		return 0, httpx.Fail(http.StatusConflict, "A price in your cart has changed. Please review the new total.")
	}

	// 3. Reserve keys and attach them to the order.
	for _, l := range lines {
		var itemID int64
		if err := tx.QueryRowContext(ctx, `
			INSERT INTO orders.items(order_id, offer_id, product_name, product_slug, seller_name, quantity, unit_cents)
			VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id`,
			orderID, l.OfferID, l.Name, l.Slug, l.Seller, l.Quantity, l.UnitCents).Scan(&itemID); err != nil {
			return 0, err
		}
		// FOR UPDATE locks the chosen keys. SKIP LOCKED makes a second buyer take
		// different keys instead of waiting for, or fighting over, the same ones.
		res, err := tx.ExecContext(ctx, `
			UPDATE market.keys SET order_item_id = $1 WHERE id IN (
				SELECT id FROM market.keys WHERE offer_id = $2 AND order_item_id IS NULL
				ORDER BY id LIMIT $3 FOR UPDATE SKIP LOCKED)`, itemID, l.OfferID, l.Quantity)
		if err != nil {
			return 0, err
		}
		if n, _ := res.RowsAffected(); int(n) != l.Quantity {
			return 0, httpx.Fail(http.StatusConflict, fmt.Sprintf("Not enough stock left for %s from %s.", l.Name, l.Seller))
		}
		if err := sales.Record(ctx, tx, l.productID, l.Quantity); err != nil {
			return 0, err
		}
	}

	// 4. Charge. On failure the rollback puts the keys back on sale.
	ref, err := s.Payments.Charge(ctx, total, req.PaymentMethod)
	if errors.Is(err, ErrDeclined) {
		return 0, httpx.Fail(http.StatusPaymentRequired, "The payment was declined. You have not been charged.")
	}
	if err != nil {
		return 0, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE orders.orders SET total_cents = $1, payment_ref = $2 WHERE id = $3`, total, ref, orderID); err != nil {
		return 0, err
	}
	return orderID, tx.Commit()
}

type orderItem struct {
	Name      string   `json:"name"`
	Slug      string   `json:"slug"`
	Seller    string   `json:"seller"`
	Quantity  int      `json:"quantity"`
	UnitCents int      `json:"unitCents"`
	Keys      []string `json:"keys"`
}

type order struct {
	ID         int64       `json:"id"`
	TotalCents int         `json:"totalCents"`
	CreatedAt  time.Time   `json:"createdAt"`
	Summary    string      `json:"summary,omitempty"`
	Items      []orderItem `json:"items,omitempty"`
}

func (s *Service) history(w http.ResponseWriter, r *http.Request, u auth.User) error {
	rows, err := s.DB.QueryContext(r.Context(), `
		SELECT o.id, o.total_cents, o.created_at, string_agg(i.product_name || ' ×' || i.quantity, ', ' ORDER BY i.id)
		FROM orders.orders o JOIN orders.items i ON i.order_id = o.id
		WHERE o.user_id = $1 GROUP BY o.id ORDER BY o.id DESC LIMIT 100`, u.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []order{}
	for rows.Next() {
		var o order
		if err := rows.Scan(&o.ID, &o.TotalCents, &o.CreatedAt, &o.Summary); err != nil {
			return err
		}
		out = append(out, o)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	return httpx.JSON(w, map[string]any{"items": out})
}

func (s *Service) detail(w http.ResponseWriter, r *http.Request, u auth.User) error {
	notFound := httpx.Fail(http.StatusNotFound, "We could not find that order.")
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return notFound
	}
	var o order
	// The user_id check is what stops people from opening each other's orders.
	err = s.DB.QueryRowContext(r.Context(), `SELECT id, total_cents, created_at FROM orders.orders WHERE id = $1 AND user_id = $2`, id, u.ID).
		Scan(&o.ID, &o.TotalCents, &o.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return notFound
	}
	if err != nil {
		return err
	}
	rows, err := s.DB.QueryContext(r.Context(), `
		SELECT i.product_name, i.product_slug, i.seller_name, i.quantity, i.unit_cents, array_agg(k.code ORDER BY k.id)
		FROM orders.items i JOIN market.keys k ON k.order_item_id = i.id
		WHERE i.order_id = $1 GROUP BY i.id ORDER BY i.id`, o.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var i orderItem
		if err := rows.Scan(&i.Name, &i.Slug, &i.Seller, &i.Quantity, &i.UnitCents, pq.Array(&i.Keys)); err != nil {
			return err
		}
		o.Items = append(o.Items, i)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	return httpx.JSON(w, o)
}
