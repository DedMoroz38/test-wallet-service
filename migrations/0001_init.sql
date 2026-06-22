CREATE TABLE IF NOT EXISTS players (
    id         TEXT        PRIMARY KEY,
    currency   TEXT        NOT NULL,
    balance    BIGINT      NOT NULL DEFAULT 0 CHECK (balance >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS transactions (
    transaction_id  TEXT        PRIMARY KEY,
    player_id       TEXT        NOT NULL REFERENCES players(id),
    type            TEXT        NOT NULL CHECK (type IN ('withdraw', 'deposit')),
    status          TEXT        NOT NULL CHECK (status IN ('applied', 'cancelled')),
    amount          BIGINT      NOT NULL CHECK (amount >= 0),
    currency        TEXT        NOT NULL,
    balance_before  BIGINT      NOT NULL,
    balance_after   BIGINT      NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_transactions_player_id ON transactions(player_id);
