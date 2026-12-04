-- +goose Up

CREATE TABLE tickets (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ticket_code VARCHAR(50) NOT NULL UNIQUE,

    booking_id UUID NOT NULL,
    booking_item_id UUID NOT NULL
        REFERENCES booking_items(id) ON DELETE RESTRICT,
    event_id UUID NOT NULL,
    ticket_type_id UUID NOT NULL
        REFERENCES ticket_types(id) ON DELETE RESTRICT,

    -- Store a random, unguessable token; encode it in the QR code.
    qr_token UUID NOT NULL DEFAULT gen_random_uuid() UNIQUE,

    status VARCHAR(20) NOT NULL DEFAULT 'valid'
        CHECK (status IN ('valid', 'used', 'cancelled', 'refunded')),

    issued_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_tickets_booking_event
        FOREIGN KEY (booking_id, event_id)
        REFERENCES bookings(id, event_id) ON DELETE RESTRICT,

    CONSTRAINT fk_tickets_booking_item_details
        FOREIGN KEY (booking_item_id, booking_id, event_id, ticket_type_id)
        REFERENCES booking_items(id, booking_id, event_id, ticket_type_id)
        ON DELETE RESTRICT,

    CONSTRAINT fk_tickets_ticket_type_event
        FOREIGN KEY (ticket_type_id, event_id)
        REFERENCES ticket_types(id, event_id) ON DELETE RESTRICT,

    UNIQUE (booking_item_id, id),
    UNIQUE (id, event_id)
);

CREATE INDEX idx_tickets_booking_id ON tickets(booking_id);
CREATE INDEX idx_tickets_event_status ON tickets(event_id, status);
CREATE INDEX idx_tickets_ticket_type_id ON tickets(ticket_type_id);

CREATE TABLE check_ins (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ticket_id UUID NOT NULL UNIQUE
        REFERENCES tickets(id) ON DELETE RESTRICT,
    scanner_user_id UUID NOT NULL
        REFERENCES users(id) ON DELETE RESTRICT,
    checked_in_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    notes TEXT
);

CREATE INDEX idx_check_ins_scanner_user_id
    ON check_ins(scanner_user_id);
CREATE INDEX idx_check_ins_checked_in_at
    ON check_ins(checked_in_at);

-- +goose Down

DROP TABLE IF EXISTS check_ins;
DROP TABLE IF EXISTS tickets;
