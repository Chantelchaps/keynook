-- One Postgres database, one schema per service.
-- Rule: a service only WRITES to its own schema(s).
CREATE EXTENSION IF NOT EXISTS pg_trgm;  -- typo-tolerant text matching

CREATE SCHEMA IF NOT EXISTS catalog;  -- what is for sale
CREATE SCHEMA IF NOT EXISTS market;   -- who sells it, for how much, and the keys
CREATE SCHEMA IF NOT EXISTS content;  -- homepage layout and banners
CREATE SCHEMA IF NOT EXISTS deals;    -- today's deals
CREATE SCHEMA IF NOT EXISTS sales;    -- sales counters (best sellers)
CREATE SCHEMA IF NOT EXISTS auth;     -- users and login sessions
CREATE SCHEMA IF NOT EXISTS orders;   -- completed purchases

CREATE TABLE IF NOT EXISTS catalog.products (
  id           BIGSERIAL PRIMARY KEY,
  slug         TEXT NOT NULL UNIQUE,
  name         TEXT NOT NULL,
  platform     TEXT NOT NULL,
  type         TEXT NOT NULL,
  region       TEXT NOT NULL,
  genre        TEXT NOT NULL,
  description  TEXT NOT NULL,
  release_year INT  NOT NULL,
  list_cents   INT  NOT NULL CHECK (list_cents > 0), -- normal shop price, shown crossed out
  cover_hue    INT  NOT NULL,                        -- colour for the generated cover
  search_text  TEXT NOT NULL                         -- lowercase name + nicknames ("gta 5")
);

CREATE TABLE IF NOT EXISTS market.sellers (
  id BIGSERIAL PRIMARY KEY,
  name TEXT NOT NULL UNIQUE,
  rating_percent NUMERIC(4,1) NOT NULL,
  sales_count INT NOT NULL
);

-- An offer = one seller selling one product at one price.
CREATE TABLE IF NOT EXISTS market.offers (
  id BIGSERIAL PRIMARY KEY,
  product_id BIGINT NOT NULL REFERENCES catalog.products(id),
  seller_id  BIGINT NOT NULL REFERENCES market.sellers(id),
  price_cents INT NOT NULL CHECK (price_cents > 0),
  UNIQUE (product_id, seller_id)
);

CREATE TABLE IF NOT EXISTS auth.users (
  id BIGSERIAL PRIMARY KEY,
  email TEXT NOT NULL UNIQUE,
  name TEXT NOT NULL,
  password_hash TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS auth.sessions (
  token_hash TEXT PRIMARY KEY,           -- SHA-256 of the cookie, never the cookie itself
  user_id BIGINT NOT NULL REFERENCES auth.users(id) ON DELETE CASCADE,
  expires_at TIMESTAMPTZ NOT NULL
);

CREATE TABLE IF NOT EXISTS orders.orders (
  id BIGSERIAL PRIMARY KEY,
  user_id BIGINT NOT NULL REFERENCES auth.users(id),
  total_cents INT NOT NULL,
  payment_ref TEXT NOT NULL,
  idempotency_key TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (user_id, idempotency_key)      -- a double-click can never create two orders
);

-- Names and prices are copied here so old receipts never change.
CREATE TABLE IF NOT EXISTS orders.items (
  id BIGSERIAL PRIMARY KEY,
  order_id BIGINT NOT NULL REFERENCES orders.orders(id),
  offer_id BIGINT NOT NULL REFERENCES market.offers(id),
  product_name TEXT NOT NULL,
  product_slug TEXT NOT NULL,
  seller_name TEXT NOT NULL,
  quantity INT NOT NULL CHECK (quantity > 0),
  unit_cents INT NOT NULL
);

-- Stock is not a number: it is the count of keys not yet attached to an order.
CREATE TABLE IF NOT EXISTS market.keys (
  id BIGSERIAL PRIMARY KEY,
  offer_id BIGINT NOT NULL REFERENCES market.offers(id),
  code TEXT NOT NULL UNIQUE,
  order_item_id BIGINT REFERENCES orders.items(id)   -- NULL = still for sale
);
CREATE INDEX IF NOT EXISTS keys_unsold ON market.keys (offer_id) WHERE order_item_id IS NULL;
CREATE INDEX IF NOT EXISTS keys_by_item ON market.keys (order_item_id) WHERE order_item_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS content.blocks (
  id BIGSERIAL PRIMARY KEY,
  position INT NOT NULL,
  kind TEXT NOT NULL,        -- which React component draws it
  title TEXT NOT NULL,
  endpoint TEXT NOT NULL,    -- which API the block loads its data from
  link TEXT NOT NULL DEFAULT '',
  enabled BOOLEAN NOT NULL DEFAULT TRUE
);
CREATE TABLE IF NOT EXISTS content.banners (
  id BIGSERIAL PRIMARY KEY,
  position INT NOT NULL,
  title TEXT NOT NULL, subtitle TEXT NOT NULL, cta TEXT NOT NULL,
  link TEXT NOT NULL, hue INT NOT NULL
);
CREATE TABLE IF NOT EXISTS content.shortcuts (
  id BIGSERIAL PRIMARY KEY,
  position INT NOT NULL,
  label TEXT NOT NULL, icon TEXT NOT NULL, link TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS deals.items (
  product_id BIGINT PRIMARY KEY,
  position INT NOT NULL
);
CREATE TABLE IF NOT EXISTS sales.product_stats (
  product_id BIGINT PRIMARY KEY,
  units_sold INT NOT NULL
);

-- What a product card needs: product + cheapest offer that is in stock.
CREATE OR REPLACE VIEW catalog.product_cards AS
SELECT p.*, o.min_cents, COALESCE(o.offer_count, 0) AS offer_count
FROM catalog.products p
LEFT JOIN (
  SELECT product_id, min(price_cents) AS min_cents, count(*) AS offer_count
  FROM market.offers f
  WHERE EXISTS (SELECT 1 FROM market.keys k WHERE k.offer_id = f.id AND k.order_item_id IS NULL)
  GROUP BY product_id
) o ON o.product_id = p.id;
