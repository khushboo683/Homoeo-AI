-- Split "medicine" into remedy (what it is) and product (what is sold).

CREATE EXTENSION IF NOT EXISTS pg_trgm;

ALTER TABLE cart_items DROP CONSTRAINT cart_items_medicine_id_fkey;
ALTER TABLE order_items DROP CONSTRAINT order_items_medicine_id_fkey;
DROP TABLE medicines;

CREATE TABLE remedies (
    id          BIGSERIAL PRIMARY KEY,
    name        TEXT NOT NULL UNIQUE,      -- e.g. Arnica Montana
    common_name TEXT,                      -- e.g. Leopard's bane
    description TEXT,
    keywords    TEXT[] NOT NULL DEFAULT '{}'   -- indications/symptoms, used by AI matching
);

CREATE TABLE products (
    id          BIGSERIAL PRIMARY KEY,
    remedy_id   BIGINT NOT NULL REFERENCES remedies(id),
    brand       TEXT NOT NULL,
    potency     TEXT NOT NULL,             -- 6C, 30C, 200C, 1M, Q
    form        TEXT NOT NULL,             -- dilution, globules, tablets, mother tincture
    pack_size   TEXT NOT NULL,             -- 30 ml, 10 g
    price_paise INTEGER NOT NULL CHECK (price_paise >= 0),
    stock       INTEGER NOT NULL DEFAULT 0 CHECK (stock >= 0),
    requires_rx BOOLEAN NOT NULL DEFAULT FALSE,
    active      BOOLEAN NOT NULL DEFAULT TRUE,
    UNIQUE (remedy_id, brand, potency, form, pack_size)
);

CREATE INDEX remedies_name_trgm ON remedies USING gin (name gin_trgm_ops);
CREATE INDEX remedies_common_trgm ON remedies USING gin (common_name gin_trgm_ops);
CREATE INDEX products_remedy_idx ON products (remedy_id);

ALTER TABLE cart_items  ADD CONSTRAINT cart_items_product_fk  FOREIGN KEY (medicine_id) REFERENCES products(id);
ALTER TABLE order_items ADD CONSTRAINT order_items_product_fk FOREIGN KEY (medicine_id) REFERENCES products(id);
ALTER TABLE cart_items  RENAME COLUMN medicine_id TO product_id;
ALTER TABLE order_items RENAME COLUMN medicine_id TO product_id;
