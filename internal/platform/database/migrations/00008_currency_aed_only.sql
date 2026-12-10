-- +goose Up
-- The store sells only in UAE dirhams. Relabel any older rows (the first schema
-- defaulted to another currency) and make the database refuse anything but AED.
UPDATE product_variants SET currency = 'AED', updated_at = now() WHERE currency <> 'AED';

ALTER TABLE product_variants
    ADD CONSTRAINT product_variants_currency_aed CHECK (currency = 'AED');

-- +goose Down
ALTER TABLE product_variants DROP CONSTRAINT product_variants_currency_aed;
