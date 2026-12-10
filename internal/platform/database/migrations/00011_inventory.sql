-- +goose Up
-- Stock batches (batch code + best-before) and a ledger of every stock change.
ALTER TABLE product_variants
    ADD COLUMN reserved            integer NOT NULL DEFAULT 0 CHECK (reserved >= 0),
    ADD COLUMN low_stock_threshold integer NOT NULL DEFAULT 5 CHECK (low_stock_threshold >= 0),
    ADD CONSTRAINT product_variants_reserved_within_stock CHECK (reserved <= stock);

CREATE TABLE inventory_batches (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    variant_id  uuid NOT NULL REFERENCES product_variants (id) ON DELETE CASCADE,
    batch_code  text NOT NULL CHECK (char_length(batch_code) BETWEEN 1 AND 64),
    best_before date NOT NULL,
    quantity    integer NOT NULL CHECK (quantity >= 0),
    received    integer NOT NULL CHECK (received > 0),
    created_at  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (variant_id, batch_code)
);
CREATE INDEX inventory_batches_fefo_idx ON inventory_batches (variant_id, best_before) WHERE quantity > 0;

CREATE TABLE stock_movements (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    variant_id   uuid NOT NULL REFERENCES product_variants (id) ON DELETE CASCADE,
    delta        integer NOT NULL CHECK (delta <> 0),
    reason       text NOT NULL CHECK (reason IN ('restock', 'adjust', 'order', 'return', 'cancel')),
    reference_id uuid,
    actor_id     uuid REFERENCES accounts (id) ON DELETE SET NULL,
    note         text NOT NULL DEFAULT '' CHECK (char_length(note) <= 300),
    stock_after  integer NOT NULL CHECK (stock_after >= 0),
    created_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX stock_movements_variant_idx ON stock_movements (variant_id, created_at DESC);

-- Opening balance, so the ledger adds up to the current stock.
INSERT INTO stock_movements (variant_id, delta, reason, note, stock_after)
SELECT id, stock, 'adjust', 'opening balance', stock FROM product_variants WHERE stock > 0;

-- +goose Down
DROP TABLE stock_movements;
DROP TABLE inventory_batches;
ALTER TABLE product_variants
    DROP CONSTRAINT product_variants_reserved_within_stock,
    DROP COLUMN low_stock_threshold,
    DROP COLUMN reserved;
