-- +goose Up
-- pg_trgm is a trusted extension; it speeds up ILIKE '%text%' searches on names.
CREATE EXTENSION IF NOT EXISTS pg_trgm WITH SCHEMA public;

ALTER TABLE products ADD COLUMN search_vector tsvector NOT NULL DEFAULT ''::tsvector;

CREATE INDEX products_search_idx ON products USING gin (search_vector);
CREATE INDEX products_name_trgm_idx ON products USING gin (name public.gin_trgm_ops);
CREATE INDEX categories_name_trgm_idx ON categories USING gin (name public.gin_trgm_ops);

-- Keep this expression identical to refreshSearchSQL in internal/catalog/repository.go.
UPDATE products p
SET search_vector =
        setweight(to_tsvector('english', p.name), 'A') ||
        setweight(to_tsvector('english', COALESCE(b.name, '')), 'B') ||
        setweight(to_tsvector('english', COALESCE(t.names, '')), 'C') ||
        setweight(to_tsvector('english', p.short_description || ' ' || p.ingredients_text), 'D')
FROM products src
LEFT JOIN brands b ON b.id = src.brand_id
LEFT JOIN LATERAL (
    SELECT string_agg(tg.name, ' ') AS names
    FROM product_tags pt
    JOIN tags tg ON tg.id = pt.tag_id
    WHERE pt.product_id = src.id
) t ON true
WHERE src.id = p.id;

-- +goose Down
DROP INDEX categories_name_trgm_idx;
DROP INDEX products_name_trgm_idx;
DROP INDEX products_search_idx;
ALTER TABLE products DROP COLUMN search_vector;
