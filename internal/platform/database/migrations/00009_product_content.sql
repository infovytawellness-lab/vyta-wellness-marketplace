-- +goose Up
-- Highlight tiles ("24 g PROTEIN") and the rich "Product details" blocks.
CREATE TABLE product_highlights (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    product_id uuid NOT NULL REFERENCES products (id) ON DELETE CASCADE,
    value      text NOT NULL CHECK (char_length(value) BETWEEN 1 AND 40),
    label      text NOT NULL CHECK (char_length(label) BETWEEN 1 AND 60),
    icon       text NOT NULL DEFAULT '' CHECK (char_length(icon) <= 300),
    sort_order integer NOT NULL DEFAULT 0
);
CREATE INDEX product_highlights_product_idx ON product_highlights (product_id, sort_order);

ALTER TABLE products
    ADD COLUMN content jsonb NOT NULL DEFAULT '[]'::jsonb
        CHECK (jsonb_typeof(content) = 'array');

-- +goose Down
ALTER TABLE products DROP COLUMN content;
DROP TABLE product_highlights;
