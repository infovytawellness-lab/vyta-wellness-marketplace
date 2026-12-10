-- +goose Up
CREATE TABLE reviews (
    id                   uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    product_id           uuid NOT NULL REFERENCES products (id) ON DELETE CASCADE,
    variant_id           uuid REFERENCES product_variants (id) ON DELETE SET NULL,
    account_id           uuid NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    order_item_id        uuid, -- linked to order items in Phase 3
    rating               smallint NOT NULL CHECK (rating BETWEEN 1 AND 5),
    title                text NOT NULL DEFAULT '' CHECK (char_length(title) <= 150),
    body                 text NOT NULL DEFAULT '' CHECK (char_length(body) <= 5000),
    language             text NOT NULL DEFAULT 'en' CHECK (language ~ '^[a-z]{2}$'),
    status               text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'rejected')),
    is_verified_purchase boolean NOT NULL DEFAULT false,
    helpful_count        integer NOT NULL DEFAULT 0 CHECK (helpful_count >= 0),
    created_at           timestamptz NOT NULL DEFAULT now(),
    updated_at           timestamptz NOT NULL DEFAULT now(),
    UNIQUE (product_id, account_id)
);
CREATE INDEX reviews_product_status_idx ON reviews (product_id, status, created_at DESC);
CREATE INDEX reviews_status_idx ON reviews (status, created_at);
CREATE INDEX reviews_account_idx ON reviews (account_id, created_at DESC);

CREATE TABLE review_scores (
    review_id uuid NOT NULL REFERENCES reviews (id) ON DELETE CASCADE,
    criterion text NOT NULL CHECK (criterion IN ('flavor', 'texture', 'appearance', 'dissolution')),
    score     smallint NOT NULL CHECK (score BETWEEN 1 AND 5),
    PRIMARY KEY (review_id, criterion)
);

CREATE TABLE review_helpful (
    review_id  uuid NOT NULL REFERENCES reviews (id) ON DELETE CASCADE,
    account_id uuid NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (review_id, account_id)
);

-- Kept up to date from approved reviews whenever a review changes.
CREATE TABLE product_rating_summary (
    product_id      uuid PRIMARY KEY REFERENCES products (id) ON DELETE CASCADE,
    avg_rating      numeric(3, 2) NOT NULL DEFAULT 0,
    review_count    integer NOT NULL DEFAULT 0,
    count_1         integer NOT NULL DEFAULT 0,
    count_2         integer NOT NULL DEFAULT 0,
    count_3         integer NOT NULL DEFAULT 0,
    count_4         integer NOT NULL DEFAULT 0,
    count_5         integer NOT NULL DEFAULT 0,
    avg_flavor      numeric(3, 2),
    avg_texture     numeric(3, 2),
    avg_appearance  numeric(3, 2),
    avg_dissolution numeric(3, 2),
    updated_at      timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE product_rating_summary;
DROP TABLE review_helpful;
DROP TABLE review_scores;
DROP TABLE reviews;
