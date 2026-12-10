-- +goose Up
ALTER TABLE accounts
    ADD COLUMN role text NOT NULL DEFAULT 'customer'
        CHECK (role IN ('customer', 'support', 'manager', 'admin')),
    ADD COLUMN is_blocked boolean NOT NULL DEFAULT false,
    ADD COLUMN created_at timestamptz NOT NULL DEFAULT now(),
    ADD COLUMN updated_at timestamptz NOT NULL DEFAULT now();

CREATE INDEX accounts_staff_role_idx ON accounts (role) WHERE role <> 'customer';

-- +goose Down
DROP INDEX accounts_staff_role_idx;
ALTER TABLE accounts
    DROP COLUMN updated_at,
    DROP COLUMN created_at,
    DROP COLUMN is_blocked,
    DROP COLUMN role;
