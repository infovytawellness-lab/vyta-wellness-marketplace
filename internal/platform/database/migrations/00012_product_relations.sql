-- +goose Up
CREATE TABLE product_relations (
    product_id         uuid NOT NULL REFERENCES products (id) ON DELETE CASCADE,
    related_product_id uuid NOT NULL REFERENCES products (id) ON DELETE CASCADE,
    type               text NOT NULL CHECK (type IN ('similar', 'bought_together', 'upsell')),
    sort_order         integer NOT NULL DEFAULT 0,
    PRIMARY KEY (product_id, related_product_id, type),
    CHECK (product_id <> related_product_id)
);
CREATE INDEX product_relations_lookup_idx ON product_relations (product_id, type, sort_order);

-- +goose Down
DROP TABLE product_relations;
