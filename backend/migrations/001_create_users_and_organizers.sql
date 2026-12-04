-- +goose Up

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    full_name VARCHAR(150) NOT NULL,
    email VARCHAR(255) NOT NULL UNIQUE,
    phone VARCHAR(30) UNIQUE,
    password_hash TEXT NOT NULL,
    role VARCHAR(30) NOT NULL
        CHECK (role IN ('customer', 'organizer', 'pos_operator', 'scanner', 'admin')),
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE organizers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL UNIQUE
        REFERENCES users(id) ON DELETE RESTRICT,
    organization_name VARCHAR(200) NOT NULL,
    contact_email VARCHAR(255),
    contact_phone VARCHAR(30),
    description TEXT,
    address TEXT,
    verification_status VARCHAR(30) NOT NULL DEFAULT 'pending'
        CHECK (verification_status IN ('pending', 'approved', 'rejected')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Associates POS operators and scanners with the organizer they work for.
CREATE TABLE organizer_staff (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organizer_id UUID NOT NULL
        REFERENCES organizers(id) ON DELETE RESTRICT,
    user_id UUID NOT NULL
        REFERENCES users(id) ON DELETE RESTRICT,
    staff_role VARCHAR(30) NOT NULL
        CHECK (staff_role IN ('pos_operator', 'scanner')),
    assigned_by UUID
        REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (organizer_id, user_id)
);

CREATE INDEX idx_users_role ON users(role);
CREATE INDEX idx_organizers_verification_status
    ON organizers(verification_status);
CREATE INDEX idx_organizer_staff_user_id
    ON organizer_staff(user_id);
CREATE INDEX idx_organizer_staff_organizer_role
    ON organizer_staff(organizer_id, staff_role);

-- +goose Down

DROP TABLE IF EXISTS organizer_staff;
DROP TABLE IF EXISTS organizers;
DROP TABLE IF EXISTS users;
