-- +goose Up

CREATE TABLE bookings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    booking_reference VARCHAR(40) NOT NULL UNIQUE,
    event_id UUID NOT NULL
        REFERENCES events(id) ON DELETE RESTRICT,
    customer_user_id UUID
        REFERENCES users(id) ON DELETE RESTRICT,

    -- Buyer details also support walk-in POS customers without accounts.
    buyer_name VARCHAR(150) NOT NULL,
    buyer_email VARCHAR(255),
    buyer_phone VARCHAR(30),

    sales_channel VARCHAR(20) NOT NULL
        CHECK (sales_channel IN ('online', 'pos')),
    sold_by_user_id UUID
        REFERENCES users(id) ON DELETE RESTRICT,

    status VARCHAR(20) NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'confirmed', 'cancelled', 'expired')),

    total_amount NUMERIC(12, 2) NOT NULL CHECK (total_amount >= 0),
    currency CHAR(3) NOT NULL DEFAULT 'ETB',
    idempotency_key VARCHAR(120),
    expires_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_booking_channel_operator CHECK (
        (sales_channel = 'pos' AND sold_by_user_id IS NOT NULL)
        OR
        (sales_channel = 'online' AND sold_by_user_id IS NULL)
    ),
    UNIQUE (id, event_id)
);

-- Prevents the same client request from creating multiple bookings.
CREATE UNIQUE INDEX uq_bookings_idempotency_key
    ON bookings(idempotency_key)
    WHERE idempotency_key IS NOT NULL;

CREATE INDEX idx_bookings_customer_user_id
    ON bookings(customer_user_id);
CREATE INDEX idx_bookings_event_status
    ON bookings(event_id, status);
CREATE INDEX idx_bookings_sold_by_user_id
    ON bookings(sold_by_user_id);

CREATE TABLE booking_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    booking_id UUID NOT NULL,
    event_id UUID NOT NULL,
    ticket_type_id UUID NOT NULL,
    quantity INTEGER NOT NULL CHECK (quantity > 0),
    unit_price NUMERIC(12, 2) NOT NULL CHECK (unit_price >= 0),
    subtotal NUMERIC(12, 2) NOT NULL CHECK (
        subtotal >= 0 AND subtotal = quantity * unit_price
    ),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_booking_items_booking_event
        FOREIGN KEY (booking_id, event_id)
        REFERENCES bookings(id, event_id) ON DELETE RESTRICT,

    CONSTRAINT fk_booking_items_ticket_event
        FOREIGN KEY (ticket_type_id, event_id)
        REFERENCES ticket_types(id, event_id) ON DELETE RESTRICT,

    UNIQUE (booking_id, ticket_type_id),
    UNIQUE (id, booking_id, event_id, ticket_type_id)
);

CREATE INDEX idx_booking_items_booking_id ON booking_items(booking_id);
CREATE INDEX idx_booking_items_ticket_type_id
    ON booking_items(ticket_type_id);

-- +goose Down

DROP TABLE IF EXISTS booking_items;
DROP TABLE IF EXISTS bookings;
