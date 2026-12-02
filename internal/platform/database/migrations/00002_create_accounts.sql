-- +goose Up
CREATE TABLE accounts (
    id uuid PRIMARY KEY,
    email text NOT NULL UNIQUE,
    username text UNIQUE,
    password_hash bytea,
    first_name text NOT NULL DEFAULT '',
    last_name text NOT NULL DEFAULT '',
    address text NOT NULL DEFAULT '',
    phone_number text NOT NULL DEFAULT '',
    emirates_id_ciphertext bytea,
    CHECK ((username IS NULL) = (password_hash IS NULL))
);

CREATE TABLE account_identities (
    account_id uuid NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    provider text NOT NULL CHECK (provider IN ('google', 'apple')),
    subject text NOT NULL,
    PRIMARY KEY (provider, subject),
    UNIQUE (account_id, provider)
);

CREATE TABLE account_sessions (
    token_hash bytea PRIMARY KEY,
    account_id uuid NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    expires_at timestamptz NOT NULL
);
CREATE INDEX account_sessions_account_idx ON account_sessions (account_id);
CREATE INDEX account_sessions_expires_idx ON account_sessions (expires_at);

CREATE TABLE account_oauth_challenges (
    nonce_hash bytea PRIMARY KEY,
    provider text NOT NULL CHECK (provider IN ('google', 'apple')),
    session_scope bytea NOT NULL,
    expires_at timestamptz NOT NULL
);
CREATE INDEX account_oauth_challenges_expires_idx ON account_oauth_challenges (expires_at);

-- +goose Down
DROP TABLE account_oauth_challenges;
DROP TABLE account_sessions;
DROP TABLE account_identities;
DROP TABLE accounts;
