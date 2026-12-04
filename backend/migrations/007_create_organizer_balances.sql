-- +goose Up

CREATE TABLE organizer_balances (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organizer_id UUID NOT NULL
        REFERENCES organizers(id) ON DELETE RESTRICT,
    currency CHAR(3) NOT NULL DEFAULT 'ETB',

    available_amount NUMERIC(14, 2) NOT NULL DEFAULT 0
        CHECK (available_amount >= 0),
    pending_payout_amount NUMERIC(14, 2) NOT NULL DEFAULT 0
        CHECK (pending_payout_amount >= 0),

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE (organizer_id, currency),
    UNIQUE (id, organizer_id)
);

-- Immutable accounting history. Balance changes should be performed
-- in a database transaction together with their ledger entry.
CREATE TABLE balance_transactions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organizer_id UUID NOT NULL
        REFERENCES organizers(id) ON DELETE RESTRICT,
    balance_id UUID NOT NULL
        REFERENCES organizer_balances(id) ON DELETE RESTRICT,

    transaction_type VARCHAR(30) NOT NULL
        CHECK (transaction_type IN (
            'ticket_sale_credit',
            'refund_debit',
            'payout_reserved',
            'payout_released',
            'payout_paid',
            'adjustment_credit',
            'adjustment_debit'
        )),

    amount NUMERIC(14, 2) NOT NULL CHECK (amount > 0),
    currency CHAR(3) NOT NULL DEFAULT 'ETB',

    -- source_id is intentionally not a foreign key because it can
    -- refer to different source tables (payment, payout, refund, etc.).
    source_type VARCHAR(30) NOT NULL,
    source_id UUID NOT NULL,

    description TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_balance_transaction_balance_owner
        FOREIGN KEY (balance_id, organizer_id)
        REFERENCES organizer_balances(id, organizer_id) ON DELETE RESTRICT
);

-- Makes replaying the same source operation unable to create a second
-- ledger entry of the same type.
CREATE UNIQUE INDEX uq_balance_transaction_source
    ON balance_transactions(organizer_id, transaction_type, source_type, source_id);

CREATE INDEX idx_balance_transactions_organizer_created
    ON balance_transactions(organizer_id, created_at DESC);

-- +goose Down

DROP TABLE IF EXISTS balance_transactions;
DROP TABLE IF EXISTS organizer_balances;
