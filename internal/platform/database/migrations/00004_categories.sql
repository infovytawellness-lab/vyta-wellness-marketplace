-- +goose Up
-- path is the slash-joined chain of slugs from the root, e.g. "build-muscle/creatine".
-- It is unique, so a slug is unique among its siblings, and the same slug can
-- appear under different parents (Creatine is under two top-level categories).
CREATE TABLE categories (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    parent_id       uuid REFERENCES categories (id) ON DELETE RESTRICT,
    slug            text NOT NULL
                    CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$' AND slug NOT IN ('products', 'tree')),
    path            text NOT NULL UNIQUE,
    name            text NOT NULL CHECK (name <> ''),
    description     text NOT NULL DEFAULT '',
    image_url       text NOT NULL DEFAULT '',
    sort_order      integer NOT NULL DEFAULT 0,
    is_active       boolean NOT NULL DEFAULT true,
    show_in_menu    boolean NOT NULL DEFAULT true,
    seo_title       text NOT NULL DEFAULT '',
    seo_description text NOT NULL DEFAULT '',
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    CHECK (parent_id IS DISTINCT FROM id)
);

CREATE INDEX categories_parent_idx ON categories (parent_id, sort_order);
CREATE INDEX categories_path_prefix_idx ON categories (path text_pattern_ops);

CREATE TABLE product_categories (
    product_id  uuid NOT NULL REFERENCES products (id) ON DELETE CASCADE,
    category_id uuid NOT NULL REFERENCES categories (id) ON DELETE RESTRICT,
    sort_order  integer NOT NULL DEFAULT 0,
    PRIMARY KEY (product_id, category_id)
);

CREATE INDEX product_categories_category_idx ON product_categories (category_id);

-- +goose Down
DROP TABLE product_categories;
DROP TABLE categories;
