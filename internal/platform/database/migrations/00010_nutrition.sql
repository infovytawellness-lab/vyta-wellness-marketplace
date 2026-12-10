-- +goose Up
-- Nutrition facts. A product has one general table (option_value_id NULL) and/or one
-- table per flavor. Rows nest one level (Fat -> of which saturates).
CREATE TABLE nutrition_tables (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    product_id      uuid NOT NULL REFERENCES products (id) ON DELETE CASCADE,
    option_value_id uuid REFERENCES option_values (id) ON DELETE CASCADE,
    basis_note      text NOT NULL DEFAULT '' CHECK (char_length(basis_note) <= 300),
    sort_order      integer NOT NULL DEFAULT 0,
    UNIQUE NULLS NOT DISTINCT (product_id, option_value_id)
);

CREATE TABLE nutrition_rows (
    id                 uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    nutrition_table_id uuid NOT NULL REFERENCES nutrition_tables (id) ON DELETE CASCADE,
    parent_row_id      uuid REFERENCES nutrition_rows (id) ON DELETE CASCADE,
    name               text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 100),
    unit               text NOT NULL DEFAULT '' CHECK (char_length(unit) <= 20),
    per_serving        numeric(12, 3),
    per_100g           numeric(12, 3),
    per_daily_serving  numeric(12, 3),
    ri_percent         numeric(7, 2),
    sort_order         integer NOT NULL DEFAULT 0
);
CREATE INDEX nutrition_rows_table_idx ON nutrition_rows (nutrition_table_id, sort_order);

-- +goose Down
DROP TABLE nutrition_rows;
DROP TABLE nutrition_tables;
