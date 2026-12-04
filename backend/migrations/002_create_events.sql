
-- +goose Up

CREATE TABLE events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    organizer_id UUID NOT NULL
        REFERENCES organizers(id) ON DELETE RESTRICT,

    title VARCHAR(200) NOT NULL,
    description TEXT,

    category VARCHAR(30) NOT NULL
        CHECK (category IN (
            'concert',
            'conference',
            'workshop',
            'sports',
            'other'
        )),

    venue_name VARCHAR(200) NOT NULL,
    venue_address TEXT,

    starts_at TIMESTAMPTZ NOT NULL,
    ends_at TIMESTAMPTZ NOT NULL,

    event_image TEXT,

    status VARCHAR(30) NOT NULL DEFAULT 'draft'
        CHECK (status IN (
            'draft',
            'published',
            'cancelled'
        )),

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_event_time_range
        CHECK (ends_at > starts_at)
);

CREATE INDEX idx_events_organizer_id
    ON events(organizer_id);

CREATE INDEX idx_events_status_starts_at
    ON events(status, starts_at);

CREATE INDEX idx_events_category
    ON events(category);

-- +goose Down

DROP TABLE IF EXISTS events;
