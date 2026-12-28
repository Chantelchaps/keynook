package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"

	"keynook/internal/db"
)

// These tests run the real app against a real Postgres (TEST_DATABASE_URL).
// They wipe that database first, so never point it at real data.

type client struct {
	t    *testing.T
	base string
	http *http.Client
}

func setup(t *testing.T) (*sql.DB, string) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	conn, err := db.Open(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"catalog", "market", "content", "deals", "sales", "auth", "orders"} {
		if _, err := conn.Exec("DROP SCHEMA IF EXISTS " + s + " CASCADE"); err != nil {
			t.Fatal(err)
		}
	}
	if err := db.Prepare(context.Background(), conn); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(newApp(conn, "."))
	t.Cleanup(func() { server.Close(); conn.Close() })
	return conn, server.URL
}

func newClient(t *testing.T, base string) *client {
	jar, _ := cookiejar.New(nil)
	return &client{t, base, &http.Client{Jar: jar}}
}

func (c *client) call(method, path string, body any) (int, map[string]any) {
	c.t.Helper()
	b, _ := json.Marshal(body)
	req, _ := http.NewRequest(method, c.base+path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		c.t.Error(err)
		return 0, nil
	}
	defer res.Body.Close()
	out := map[string]any{}
	json.NewDecoder(res.Body).Decode(&out)
	return res.StatusCode, out
}

func (c *client) register(email string) {
	c.t.Helper()
	if status, out := c.call("POST", "/api/auth/register", map[string]string{"email": email, "name": "Test", "password": "long-enough"}); status != 200 {
		c.t.Fatalf("register: %d %v", status, out)
	}
}

func order(offer, quantity, total int, method, key string) map[string]any {
	return map[string]any{
		"items":              []map[string]int{{"offerId": offer, "quantity": quantity}},
		"paymentMethod":      method,
		"expectedTotalCents": total,
		"idempotencyKey":     key + "-0123456789abcdef",
	}
}

func count(t *testing.T, conn *sql.DB, q string) (n int) {
	t.Helper()
	if err := conn.QueryRow(q).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestSearch(t *testing.T) {
	_, base := setup(t)
	c := newClient(t, base)
	for q, want := range map[string]string{
		"minecraft":     "Minecraft", // exact
		"minecarft":     "Minecraft", // swapped letters
		"mincraft":      "Minecraft", // missing letter
		"mine":          "Minecraft", // partial
		"witchr 3":      "The Witcher 3",
		"cyberpnk":      "Cyberpunk",
		"gta 5":         "Grand Theft Auto V", // nickname
		"stardw vally":  "Stardew Valley",
		"ragnarok":      "God of War",
		"zelda kingdom": "The Legend of Zelda",
	} {
		_, out := c.call("GET", "/api/catalog/suggest?q="+url.QueryEscape(q), nil)
		items, _ := out["items"].([]any)
		if len(items) == 0 {
			t.Errorf("%q found nothing, want %s", q, want)
			continue
		}
		if got := items[0].(map[string]any)["name"].(string); !strings.HasPrefix(got, want) {
			t.Errorf("%q: first result %q, want %s", q, got, want)
		}
	}
	for _, q := range []string{"xyzzy", "%", "washing machine"} {
		_, out := c.call("GET", "/api/catalog/suggest?q="+url.QueryEscape(q), nil)
		if n := len(out["items"].([]any)); n != 0 {
			t.Errorf("%q should find nothing, got %d", q, n)
		}
	}
}

func TestFilters(t *testing.T) {
	_, base := setup(t)
	_, out := newClient(t, base).call("GET", "/api/catalog/products?platform=Xbox&platform=Nintendo&maxPrice=3000&sort=price_asc", nil)
	last := 0.0
	items := out["items"].([]any)
	if len(items) == 0 {
		t.Fatal("no results")
	}
	for _, i := range items {
		p := i.(map[string]any)
		price := p["minCents"].(float64)
		if p["platform"] != "Xbox" && p["platform"] != "Nintendo" || price > 3000 || price < last {
			t.Errorf("wrong item or order: %v", p)
		}
		last = price
	}
}

func TestHomepageBlocksAllLoad(t *testing.T) {
	_, base := setup(t)
	c := newClient(t, base)
	_, out := c.call("GET", "/api/content/home", nil)
	for _, b := range out["items"].([]any) {
		endpoint := b.(map[string]any)["endpoint"].(string)
		status, data := c.call("GET", endpoint, nil)
		if items, _ := data["items"].([]any); status != 200 || len(items) == 0 {
			t.Errorf("%s: status %d, %d items", endpoint, status, len(items))
		}
	}
}

func TestAuth(t *testing.T) {
	_, base := setup(t)
	c := newClient(t, base)
	if status, _ := c.call("GET", "/api/orders", nil); status != 401 {
		t.Errorf("guest saw orders: %d", status)
	}
	c.register("a@example.com")
	if status, _ := c.call("GET", "/api/orders", nil); status != 200 {
		t.Errorf("signed-in user blocked: %d", status)
	}
	c.call("POST", "/api/auth/logout", nil)
	if status, _ := c.call("GET", "/api/orders", nil); status != 401 {
		t.Errorf("still signed in after logout: %d", status)
	}
	if status, _ := c.call("POST", "/api/auth/login", map[string]string{"email": "a@example.com", "password": "wrong-one"}); status != 401 {
		t.Errorf("wrong password accepted: %d", status)
	}
	if status, _ := c.call("POST", "/api/auth/login", map[string]string{"email": "A@example.com", "password": "long-enough"}); status != 200 {
		t.Errorf("right password rejected: %d", status)
	}
}

func TestCheckout(t *testing.T) {
	conn, base := setup(t)
	price := count(t, conn, `SELECT price_cents FROM market.offers WHERE id = 1`)
	sold := `SELECT count(*) FROM market.keys WHERE order_item_id IS NOT NULL`
	c := newClient(t, base)
	if status, _ := c.call("POST", "/api/checkout", order(1, 1, price, "test-ok", "guest")); status != 401 {
		t.Errorf("guest could buy: %d", status)
	}
	c.register("a@example.com")

	if status, _ := c.call("POST", "/api/checkout", order(1, 2, price*2, "test-declined", "one")); status != 402 {
		t.Errorf("declined card: got %d", status)
	}
	if status, _ := c.call("POST", "/api/checkout", order(1, 2, 1, "test-ok", "two")); status != 409 {
		t.Errorf("tampered total: got %d", status)
	}
	if status, _ := c.call("POST", "/api/checkout", order(1, -1, -price, "test-ok", "three")); status != 400 {
		t.Errorf("negative quantity: got %d", status)
	}
	if n := count(t, conn, sold); n != 0 {
		t.Fatalf("failed checkouts used up %d keys", n)
	}
	if n := count(t, conn, `SELECT count(*) FROM orders.orders`); n != 0 {
		t.Fatalf("failed checkouts left %d orders", n)
	}

	// The same purchase sent 5 times at once must create one order.
	var wg sync.WaitGroup
	ids := make([]any, 5)
	for i := range ids {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, out := c.call("POST", "/api/checkout", order(1, 2, price*2, "test-ok", "one"))
			ids[i] = out["orderId"]
		}()
	}
	wg.Wait()
	for _, id := range ids {
		if id == nil || id != ids[0] {
			t.Errorf("different orders: %v", ids)
		}
	}
	if n := count(t, conn, sold); n != 2 {
		t.Errorf("%d keys sold, want 2", n)
	}

	path := fmt.Sprintf("/api/orders/%v", ids[0])
	_, out := c.call("GET", path, nil)
	if keys := out["items"].([]any)[0].(map[string]any)["keys"].([]any); len(keys) != 2 {
		t.Errorf("buyer got %d keys, want 2", len(keys))
	}
	other := newClient(t, base)
	other.register("b@example.com")
	if status, _ := other.call("GET", path, nil); status != 404 {
		t.Errorf("another user could open the order: %d", status)
	}
}

// 40 buyers rush for 25 keys: exactly 25 succeed and no key is sold twice.
func TestKeysAreNeverOversold(t *testing.T) {
	conn, base := setup(t)
	price := count(t, conn, `SELECT price_cents FROM market.offers WHERE id = 1`)
	c := newClient(t, base)
	c.register("a@example.com")
	var wg sync.WaitGroup
	var mu sync.Mutex
	results := map[int]int{}
	for i := range 40 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			status, _ := c.call("POST", "/api/checkout", order(1, 1, price, "test-ok", fmt.Sprint("rush", i)))
			mu.Lock()
			results[status]++
			mu.Unlock()
		}()
	}
	wg.Wait()
	if results[200] != 25 || results[409] != 15 {
		t.Errorf("got %v, want 25 x 200 and 15 x 409", results)
	}
	if n := count(t, conn, `SELECT count(DISTINCT order_item_id) FROM market.keys WHERE offer_id = 1`); n != 25 {
		t.Errorf("%d different order lines have a key, want 25", n)
	}
}
