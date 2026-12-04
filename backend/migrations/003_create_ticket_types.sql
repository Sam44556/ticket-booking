
-- +goose Up

CREATE TABLE ticket_types (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    event_id UUID NOT NULL
        REFERENCES events(id) ON DELETE RESTRICT,

    -- Ticket information
    name VARCHAR(120) NOT NULL,
    type VARCHAR(30) NOT NULL
    CHECK (type IN ('regular', 'vip', 'early_bird', 'other')),
    description TEXT,

    price NUMERIC(12, 2) NOT NULL
        CHECK (price >= 0),
    quantity_total INTEGER NOT NULL
        CHECK (quantity_total >= 0),

    quantity_sold INTEGER NOT NULL DEFAULT 0
        CHECK (quantity_sold >= 0),

    quantity_reserved INTEGER NOT NULL DEFAULT 0
        CHECK (quantity_reserved >= 0),

    max_per_order INTEGER NOT NULL DEFAULT 10
        CHECK (max_per_order > 0),

    -- Ticket sale period
    sales_start_at TIMESTAMPTZ,
    sales_end_at TIMESTAMPTZ,

    is_active BOOLEAN NOT NULL DEFAULT TRUE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    -- Inventory cannot exceed total quantity
    CONSTRAINT chk_ticket_inventory CHECK (
        quantity_sold + quantity_reserved <= quantity_total
    ),

    -- Sale end must be later than sale start
    CONSTRAINT chk_ticket_sales_range CHECK (
        sales_start_at IS NULL
        OR sales_end_at IS NULL
        OR sales_end_at > sales_start_at
    ),

    UNIQUE (event_id, name),
    UNIQUE (id, event_id)
);

-- Find all ticket types belonging to an event
CREATE INDEX idx_ticket_types_event_id
    ON ticket_types(event_id);

-- Find active ticket types for an event
CREATE INDEX idx_ticket_types_active_event
    ON ticket_types(event_id, is_active);

-- +goose Down

DROP TABLE IF EXISTS ticket_types;