-- +goose Up
ALTER TABLE tbl_organization_members
    ADD COLUMN is_default BOOLEAN NOT NULL DEFAULT FALSE;

CREATE UNIQUE INDEX uq_organization_members_default_per_user
    ON tbl_organization_members(user_id)
    WHERE is_default;

-- +goose Down
DROP INDEX IF EXISTS uq_organization_members_default_per_user;

ALTER TABLE tbl_organization_members
    DROP COLUMN IF EXISTS is_default;
