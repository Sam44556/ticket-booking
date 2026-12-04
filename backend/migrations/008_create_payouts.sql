-- +goose Up

CREATE TABLE payouts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    payout_reference VARCHAR(50) NOT NULL UNIQUE,

    organizer_id UUID NOT NULL
        REFERENCES organizers(id) ON DELETE RESTRICT,
    balance_id UUID NOT NULL,

    requested_by_user_id UUID NOT NULL
        REFERENCES users(id) ON DELETE RESTRICT,
    reviewed_by_user_id UUID
        REFERENCES users(id) ON DELETE RESTRICT,

    amount NUMERIC(14, 2) NOT NULL CHECK (amount > 0),
    currency CHAR(3) NOT NULL DEFAULT 'ETB',

    payout_method VARCHAR(30) NOT NULL
        CHECK (payout_method IN ('bank_transfer', 'mobile_money', 'other')),

    -- Store only the payout destination details required by the business.
    -- Protect sensitive destination data at application/storage level.
    destination_details JSONB NOT NULL,

    status VARCHAR(20) NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'approved', 'rejected', 'paid', 'failed')),

    admin_note TEXT,
    external_reference VARCHAR(150),

    requested_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    reviewed_at TIMESTAMPTZ,
    paid_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_payout_balance_owner
        FOREIGN KEY (balance_id, organizer_id)
        REFERENCES organizer_balances(id, organizer_id) ON DELETE RESTRICT
);

CREATE UNIQUE INDEX uq_payout_external_reference
    ON payouts(external_reference)
    WHERE external_reference IS NOT NULL;

CREATE INDEX idx_payouts_organizer_status
    ON payouts(organizer_id, status);
CREATE INDEX idx_payouts_status_requested
    ON payouts(status, requested_at);
CREATE INDEX idx_payouts_requested_by
    ON payouts(requested_by_user_id);

-- +goose Down

DROP TABLE IF EXISTS payouts;
