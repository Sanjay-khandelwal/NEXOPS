-- +goose Up
ALTER TABLE tbl_organization_members
    ADD COLUMN is_default BOOLEAN NOT NULL DEFAULT FALSE;

CREATE UNIQUE INDEX uq_organization_members_default_per_user
    ON tbl_organization_members(user_id)
    WHERE is_default;

WITH ranked_memberships AS (
    SELECT id,
           ROW_NUMBER() OVER (PARTITION BY user_id ORDER BY joined_at, id) AS position
    FROM tbl_organization_members
    WHERE status = 'active'
)
UPDATE tbl_organization_members AS members
SET is_default = TRUE
FROM ranked_memberships
WHERE members.id = ranked_memberships.id
  AND ranked_memberships.position = 1;

WITH organizations AS (
    INSERT INTO tbl_organizations (name, slug, created_by)
    SELECT users.full_name || '''s Organization',
           COALESCE(
               NULLIF(
                   TRIM(BOTH '-' FROM LEFT(
                       TRIM(BOTH '-' FROM REGEXP_REPLACE(LOWER(users.full_name), '[^a-z0-9]+', '-', 'g')),
                       103
                   )),
                   ''
               ),
               'organization'
           ) || '-organization-' || REPLACE(users.id::text, '-', ''),
           users.id
    FROM tbl_users AS users
    WHERE users.email_verified = TRUE
      AND NOT EXISTS (
          SELECT 1
          FROM tbl_organization_members AS members
          WHERE members.user_id = users.id AND members.is_default = TRUE
      )
    RETURNING id, created_by
)
INSERT INTO tbl_organization_members (organization_id, user_id, status, is_default)
SELECT id, created_by, 'active', TRUE
FROM organizations;

-- +goose Down
DROP INDEX IF EXISTS uq_organization_members_default_per_user;

ALTER TABLE tbl_organization_members
    DROP COLUMN IF EXISTS is_default;
