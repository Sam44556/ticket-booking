-- +goose Up

CREATE TABLE payments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    booking_id UUID NOT NULL
        REFERENCES bookings(id) ON DELETE RESTRICT,

    payment_method VARCHAR(20) NOT NULL
        CHECK (payment_method IN ('online', 'cash')),

    status VARCHAR(20) NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'succeeded', 'failed', 'refunded')),

    amount NUMERIC(12, 2) NOT NULL CHECK (amount >= 0),
    currency CHAR(3) NOT NULL DEFAULT 'ETB',

    -- For a simulated online provider or a POS receipt/reference.
    provider_reference VARCHAR(150),
    idempotency_key VARCHAR(120),

    processed_by_user_id UUID
        REFERENCES users(id) ON DELETE RESTRICT,
    processed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- A booking can have at most one successful payment.
CREATE UNIQUE INDEX uq_payments_one_success_per_booking
    ON payments(booking_id)
    WHERE status = 'succeeded';

-- Prevents duplicate provider callbacks/references.
CREATE UNIQUE INDEX uq_payments_provider_reference
    ON payments(provider_reference)
    WHERE provider_reference IS NOT NULL;

-- Prevents retrying the same payment request from creating duplicates.
CREATE UNIQUE INDEX uq_payments_idempotency_key
    ON payments(idempotency_key)
    WHERE idempotency_key IS NOT NULL;

CREATE INDEX idx_payments_booking_id ON payments(booking_id);
CREATE INDEX idx_payments_status ON payments(status);

-- +goose Down

DROP TABLE IF EXISTS payments;
