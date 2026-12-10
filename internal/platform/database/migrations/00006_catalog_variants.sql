-- +goose Up
CREATE TABLE brands (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name       text NOT NULL CHECK (name <> ''),
    slug       text NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    logo_url   text NOT NULL DEFAULT '',
    is_active  boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE tags (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    slug       text NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    name       text NOT NULL CHECK (name <> ''),
    type       text NOT NULL
               CHECK (type IN ('dietary', 'concept', 'certification', 'ingredient', 'opportunity')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX tags_type_idx ON tags (type, name);

ALTER TABLE products
    ADD COLUMN brand_id                  uuid REFERENCES brands (id) ON DELETE SET NULL,
    ADD COLUMN short_description         text NOT NULL DEFAULT '',
    ADD COLUMN status                    text NOT NULL DEFAULT 'draft'
                                         CHECK (status IN ('draft', 'active', 'archived')),
    ADD COLUMN is_featured               boolean NOT NULL DEFAULT false,
    ADD COLUMN ingredients_text          text NOT NULL DEFAULT '',
    ADD COLUMN allergen_warning          text NOT NULL DEFAULT '',
    ADD COLUMN usage_instructions        text NOT NULL DEFAULT '',
    ADD COLUMN recommended_daily_portion text NOT NULL DEFAULT '',
    ADD COLUMN warnings                  text NOT NULL DEFAULT '',
    ADD COLUMN legal_notice              text NOT NULL DEFAULT '',
    ADD COLUMN seo_title                 text NOT NULL DEFAULT '',
    ADD COLUMN seo_description           text NOT NULL DEFAULT '',
    ADD COLUMN published_at              timestamptz;

CREATE INDEX products_brand_idx ON products (brand_id);

CREATE TABLE product_tags (
    product_id uuid NOT NULL REFERENCES products (id) ON DELETE CASCADE,
    tag_id     uuid NOT NULL REFERENCES tags (id) ON DELETE CASCADE,
    PRIMARY KEY (product_id, tag_id)
);

CREATE INDEX product_tags_tag_idx ON product_tags (tag_id);

CREATE TABLE option_types (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    code       text NOT NULL UNIQUE CHECK (code ~ '^[a-z][a-z0-9_]{0,31}$'),
    name       text NOT NULL CHECK (name <> ''),
    sort_order integer NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE option_values (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    option_type_id uuid NOT NULL REFERENCES option_types (id) ON DELETE RESTRICT,
    value          text NOT NULL CHECK (value <> ''),
    image_url      text NOT NULL DEFAULT '',
    sort_order     integer NOT NULL DEFAULT 0,
    created_at     timestamptz NOT NULL DEFAULT now(),
    UNIQUE (option_type_id, value),
    UNIQUE (id, option_type_id)
);

CREATE TABLE product_variants (
    id                     uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    product_id             uuid NOT NULL REFERENCES products (id) ON DELETE CASCADE,
    sku                    text NOT NULL UNIQUE,
    barcode                text NOT NULL DEFAULT '',
    price_cents            bigint NOT NULL CHECK (price_cents >= 0),
    compare_at_price_cents bigint CHECK (compare_at_price_cents > price_cents),
    currency               char(3) NOT NULL DEFAULT 'AED',
    stock                  integer NOT NULL DEFAULT 0 CHECK (stock >= 0),
    net_weight_g           integer CHECK (net_weight_g > 0),
    serving_size_text      text NOT NULL DEFAULT '',
    serving_size_g         integer CHECK (serving_size_g > 0),
    servings_per_container integer CHECK (servings_per_container > 0),
    reward_points          integer NOT NULL DEFAULT 0 CHECK (reward_points >= 0),
    is_default             boolean NOT NULL DEFAULT false,
    is_active              boolean NOT NULL DEFAULT true,
    sort_order             integer NOT NULL DEFAULT 0,
    created_at             timestamptz NOT NULL DEFAULT now(),
    updated_at             timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX product_variants_product_idx ON product_variants (product_id, sort_order);
CREATE UNIQUE INDEX product_variants_one_default_idx ON product_variants (product_id) WHERE is_default;

-- One value per option type per variant; the composite key ensures the value
-- really belongs to that option type.
CREATE TABLE variant_option_values (
    variant_id      uuid NOT NULL REFERENCES product_variants (id) ON DELETE CASCADE,
    option_type_id  uuid NOT NULL REFERENCES option_types (id) ON DELETE RESTRICT,
    option_value_id uuid NOT NULL,
    PRIMARY KEY (variant_id, option_type_id),
    FOREIGN KEY (option_value_id, option_type_id)
        REFERENCES option_values (id, option_type_id) ON DELETE RESTRICT
);

CREATE INDEX variant_option_values_value_idx ON variant_option_values (option_value_id);

CREATE TABLE product_media (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    product_id uuid NOT NULL REFERENCES products (id) ON DELETE CASCADE,
    variant_id uuid REFERENCES product_variants (id) ON DELETE SET NULL,
    object_key text NOT NULL,
    url        text NOT NULL,
    alt_text   text NOT NULL DEFAULT '',
    type       text NOT NULL DEFAULT 'image' CHECK (type IN ('image', 'video')),
    sort_order integer NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX product_media_product_idx ON product_media (product_id, sort_order);

-- Move every existing product's SKU, price and stock into one default variant.
INSERT INTO product_variants (product_id, sku, price_cents, currency, stock, is_default, is_active, created_at, updated_at)
SELECT id, sku, price_cents, currency, stock, true, true, created_at, updated_at
FROM products;

UPDATE products
SET status       = CASE WHEN is_active THEN 'active' ELSE 'archived' END,
    published_at = CASE WHEN is_active THEN created_at END;

DROP INDEX idx_products_active_created;
ALTER TABLE products
    DROP COLUMN sku,
    DROP COLUMN price_cents,
    DROP COLUMN currency,
    DROP COLUMN stock,
    DROP COLUMN is_active;

CREATE INDEX products_status_published_idx ON products (status, published_at DESC);

INSERT INTO option_types (code, name, sort_order) VALUES
    ('size', 'Size', 1),
    ('flavor', 'Flavor', 2);

-- +goose Down
ALTER TABLE products
    ADD COLUMN sku         text,
    ADD COLUMN price_cents bigint,
    ADD COLUMN currency    char(3) NOT NULL DEFAULT 'USD',
    ADD COLUMN stock       integer NOT NULL DEFAULT 0,
    ADD COLUMN is_active   boolean NOT NULL DEFAULT true;

UPDATE products p
SET sku = v.sku, price_cents = v.price_cents, currency = v.currency, stock = v.stock
FROM (
    SELECT DISTINCT ON (product_id) product_id, sku, price_cents, currency, stock
    FROM product_variants
    ORDER BY product_id, is_default DESC, sort_order, created_at
) v
WHERE v.product_id = p.id;

UPDATE products
SET sku         = COALESCE(sku, 'NO-VARIANT-' || id::text),
    price_cents = COALESCE(price_cents, 0),
    is_active   = (status = 'active');

ALTER TABLE products
    ALTER COLUMN sku SET NOT NULL,
    ALTER COLUMN price_cents SET NOT NULL,
    ADD CONSTRAINT products_sku_key UNIQUE (sku),
    ADD CONSTRAINT products_price_cents_check CHECK (price_cents >= 0),
    ADD CONSTRAINT products_stock_check CHECK (stock >= 0);

DROP INDEX products_status_published_idx;
CREATE INDEX idx_products_active_created ON products (is_active, created_at DESC);

DROP TABLE product_media;
DROP TABLE variant_option_values;
DROP TABLE product_variants;
DROP TABLE option_values;
DROP TABLE option_types;
DROP TABLE product_tags;

DROP INDEX products_brand_idx;
ALTER TABLE products
    DROP COLUMN brand_id,
    DROP COLUMN short_description,
    DROP COLUMN status,
    DROP COLUMN is_featured,
    DROP COLUMN ingredients_text,
    DROP COLUMN allergen_warning,
    DROP COLUMN usage_instructions,
    DROP COLUMN recommended_daily_portion,
    DROP COLUMN warnings,
    DROP COLUMN legal_notice,
    DROP COLUMN seo_title,
    DROP COLUMN seo_description,
    DROP COLUMN published_at;

DROP TABLE tags;
DROP TABLE brands;
