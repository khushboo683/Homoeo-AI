-- Core schema for Homoeo AI (PostgreSQL)

CREATE TABLE users (
    id            BIGSERIAL PRIMARY KEY,
    email         TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    name          TEXT NOT NULL,
    phone         TEXT,
    role          TEXT NOT NULL DEFAULT 'customer' CHECK (role IN ('customer','doctor','pharmacist','admin')),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE medicines (
    id          BIGSERIAL PRIMARY KEY,
    name        TEXT NOT NULL,
    potency     TEXT NOT NULL,            -- e.g. 30C, 200C, 1M, Q
    form        TEXT NOT NULL,            -- dilution, globules, tablets, mother tincture
    pack_size   TEXT NOT NULL,            -- e.g. 30 ml
    price_paise INTEGER NOT NULL CHECK (price_paise >= 0),
    stock       INTEGER NOT NULL DEFAULT 0 CHECK (stock >= 0),
    active      BOOLEAN NOT NULL DEFAULT TRUE,
    UNIQUE (name, potency, form, pack_size)
);

CREATE TABLE carts (
    id         BIGSERIAL PRIMARY KEY,
    user_id    BIGINT NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE cart_items (
    id          BIGSERIAL PRIMARY KEY,
    cart_id     BIGINT NOT NULL REFERENCES carts(id) ON DELETE CASCADE,
    medicine_id BIGINT NOT NULL REFERENCES medicines(id),
    quantity    INTEGER NOT NULL CHECK (quantity > 0),
    source      TEXT NOT NULL DEFAULT 'manual' CHECK (source IN ('manual','prescription','ai_suggestion')),
    UNIQUE (cart_id, medicine_id)
);

CREATE TABLE prescriptions (
    id          BIGSERIAL PRIMARY KEY,
    user_id     BIGINT NOT NULL REFERENCES users(id),
    file_key    TEXT NOT NULL,
    status      TEXT NOT NULL DEFAULT 'uploaded'
                CHECK (status IN ('uploaded','parsed','confirmed','verified','rejected')),
    parsed      JSONB,                    -- items extracted from the image, pending user confirmation
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE ai_suggestions (
    id          BIGSERIAL PRIMARY KEY,
    user_id     BIGINT NOT NULL REFERENCES users(id),
    symptoms    TEXT NOT NULL,
    items       JSONB NOT NULL,           -- [{medicine_id, quantity, rationale}]
    status      TEXT NOT NULL DEFAULT 'draft'
                CHECK (status IN ('draft','pending_doctor','approved','rejected')),
    doctor_id   BIGINT REFERENCES users(id),
    doctor_note TEXT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    reviewed_at TIMESTAMPTZ
);

CREATE TABLE orders (
    id              BIGSERIAL PRIMARY KEY,
    user_id         BIGINT NOT NULL REFERENCES users(id),
    prescription_id BIGINT REFERENCES prescriptions(id),
    suggestion_id   BIGINT REFERENCES ai_suggestions(id),
    status          TEXT NOT NULL DEFAULT 'placed'
                    CHECK (status IN ('placed','paid','verified','packed','shipped','delivered','cancelled')),
    total_paise     INTEGER NOT NULL CHECK (total_paise >= 0),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE order_items (
    id          BIGSERIAL PRIMARY KEY,
    order_id    BIGINT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    medicine_id BIGINT NOT NULL REFERENCES medicines(id),
    quantity    INTEGER NOT NULL CHECK (quantity > 0),
    price_paise INTEGER NOT NULL CHECK (price_paise >= 0)  -- price snapshot at order time
);
