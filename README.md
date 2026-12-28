# KeyNook: a demo marketplace for digital keys

Internship assignment for Eneba. Visitors can browse, search, compare sellers, pay with a simulated payment and receive a (fake) key.

**Live site:** _add the link here_
**AI chat history:** _add the link here_

> Not affiliated with Eneba. The colours, typography and layout follow eneba.com, but the name, logo and cover art are original, so that a public demo cannot be mistaken for the real shop. Sellers, prices and keys are invented.

## Run it

```bash
docker compose up --build     # then open http://localhost:8080
```

Tests (they wipe the database they are pointed at, so use a separate one):

```bash
docker compose up -d db
docker compose exec db createdb -U keynook keynook_test
cd backend
TEST_DATABASE_URL="postgres://keynook:keynook@localhost:5432/keynook_test?sslmode=disable" go test -race ./...
```

## How it works

```
Browser (React + TypeScript)
   |  /api/...
Go program ── catalog   products, filters, search, product page
           ├─ content   homepage layout, banners, shortcuts
           ├─ deals     deals of the day
           ├─ sales     best sellers
           ├─ auth      accounts and sessions
           └─ orders    cart prices, checkout, order history
   |
PostgreSQL, one schema per area
```

It is a **modular monolith**: one program, split into separate services in `backend/internal`. It deploys as one free container, and a service could be moved out later because each has its own API and tables.

| Requirement | Where | How |
|---|---|---|
| Store | `catalog.go`, `Store.tsx` | Filters, price range, sorting and pages are stored in the URL |
| Homepage | `content.go`, `deals.go`, `sales.go`, `Home.tsx` | `/api/content/home` returns a list of blocks. Each block names its own endpoint and loads separately, so one failure does not break the page |
| Search | `searchCondition` in `catalog.go` | Every word must be contained in the product text (partial names) or be similar to it by trigrams (typos) |
| Product page | `catalog.go`, `Product.tsx` | Offers from several sellers, sorted by price or rating |
| Checkout | `Buy` in `orders.go` | One database transaction; see below |
| Authentication | `auth.go`, `Auth.tsx` | PBKDF2 password hashes, random session token in an HttpOnly cookie |
| Styling | `styles.css` | Design tokens at the top of the file |

## Two parts done in depth

**Search.** PostgreSQL's `pg_trgm` splits words into groups of three letters and compares them. "minecarft" and "minecraft" share enough groups to match. Nicknames such as "gta 5" are stored in `search_text`. No separate search engine is needed at this size.

**Checkout.** Stock is the number of unsold rows in `market.keys`, not a counter that could be wrong.
- *No key is sold twice:* `FOR UPDATE SKIP LOCKED` gives simultaneous buyers different keys. A test sends 40 buyers after 25 keys and checks that exactly 25 succeed.
- *A double click does not buy twice:* each purchase has an idempotency key with a unique constraint.
- *A declined payment changes nothing:* the whole transaction is rolled back.
- *Prices cannot be changed in the browser:* the server calculates them and compares the total with what the buyer saw.

## Decisions and limits

- **Simulated payment** instead of Stripe test mode, to keep the scope small. `Payments` in `payment.go` is an interface, so a provider can be added. With a real provider I would reserve the keys first and charge outside the database transaction, because a slow payment call should not hold locks.
- **Cart in the browser**, so guests can shop before signing in. It holds only offer ids and quantities, but does not follow a user to another device.
- **Search scans all products.** Fine for this catalogue. For a very large one I would use a trigram index or a search engine.
- **Not included:** email verification, password reset, login rate limiting, seller accounts, refunds, encryption of stored keys.
- **Hosting:** Render's free app sleeps when idle, so the first visit can be slow, and its free database expires after 30 days.

## How AI was used

The code was written with Claude, from the assignment PDF and my choices. The complete conversation is linked at the top.
