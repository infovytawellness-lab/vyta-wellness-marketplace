-- +goose Up
CREATE TABLE wishlist_items (
    account_id uuid NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    product_id uuid NOT NULL REFERENCES products (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (account_id, product_id)
);
CREATE INDEX wishlist_items_product_idx ON wishlist_items (product_id);

-- +goose Down
DROP TABLE wishlist_items;
