-- +goose Up

ALTER TABLE organizers
    ADD COLUMN IF NOT EXISTS verification_document TEXT;

-- +goose Down

ALTER TABLE organizers
    DROP COLUMN IF EXISTS verification_document;
