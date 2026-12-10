-- 0001_schema.sql — базовая схема магазина зубных щёток.

CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE TABLE IF NOT EXISTS categories (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    slug        text NOT NULL UNIQUE,
    name        text NOT NULL,
    description text NOT NULL DEFAULT '',
    position    int  NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS products (
    id              bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    slug            text NOT NULL UNIQUE,
    name            text NOT NULL,
    brand           text NOT NULL,
    description     text NOT NULL DEFAULT '',
    category_id     bigint NOT NULL REFERENCES categories(id),
    price_cents     bigint NOT NULL CHECK (price_cents >= 0),
    old_price_cents bigint CHECK (old_price_cents IS NULL OR old_price_cents > price_cents),
    currency        char(3) NOT NULL DEFAULT 'RUB',
    rating          double precision NOT NULL DEFAULT 0 CHECK (rating >= 0 AND rating <= 5),
    reviews_count   int  NOT NULL DEFAULT 0 CHECK (reviews_count >= 0),
    stock           int  NOT NULL DEFAULT 0 CHECK (stock >= 0),
    features        text[] NOT NULL DEFAULT '{}',
    color           text NOT NULL DEFAULT '#0EA5A4',
    is_new          boolean NOT NULL DEFAULT false,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS products_category_idx ON products (category_id);
CREATE INDEX IF NOT EXISTS products_price_idx    ON products (price_cents);
CREATE INDEX IF NOT EXISTS products_rating_idx   ON products (rating DESC, reviews_count DESC);
CREATE INDEX IF NOT EXISTS products_created_idx  ON products (created_at DESC);
CREATE INDEX IF NOT EXISTS products_brand_idx    ON products (brand);
CREATE INDEX IF NOT EXISTS products_name_trgm    ON products USING gin (name gin_trgm_ops);
CREATE INDEX IF NOT EXISTS products_desc_trgm    ON products USING gin (description gin_trgm_ops);

CREATE TABLE IF NOT EXISTS orders (
    id              bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    number          text NOT NULL UNIQUE,
    status          text NOT NULL DEFAULT 'new'
                    CHECK (status IN ('new', 'confirmed', 'cancelled')),
    customer_name   text NOT NULL,
    customer_email  text NOT NULL,
    customer_phone  text NOT NULL DEFAULT '',
    address         text NOT NULL,
    comment         text NOT NULL DEFAULT '',
    payment_method  text NOT NULL DEFAULT 'card',
    total_cents     bigint NOT NULL CHECK (total_cents >= 0),
    created_at      timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS orders_email_idx ON orders (customer_email);

CREATE TABLE IF NOT EXISTS order_items (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    order_id      bigint NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    product_id    bigint NOT NULL REFERENCES products(id),
    product_slug  text NOT NULL,
    name          text NOT NULL,
    price_cents   bigint NOT NULL CHECK (price_cents >= 0),
    quantity      int  NOT NULL CHECK (quantity > 0)
);

CREATE INDEX IF NOT EXISTS order_items_order_idx ON order_items (order_id);
