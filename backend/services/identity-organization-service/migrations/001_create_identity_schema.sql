-- +goose Up
CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE tbl_users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(255) NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    full_name VARCHAR(150) NOT NULL,
    status VARCHAR(30) NOT NULL DEFAULT 'active',
    email_verified BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE tbl_refresh_tokens (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES tbl_users(id) ON DELETE CASCADE,
    token_hash TEXT NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ,
    replaced_by UUID REFERENCES tbl_refresh_tokens(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE tbl_organizations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(200) NOT NULL,
    slug VARCHAR(150) NOT NULL UNIQUE,
    status VARCHAR(30) NOT NULL DEFAULT 'active',
    created_by UUID NOT NULL REFERENCES tbl_users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE tbl_organization_members (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL
        REFERENCES tbl_organizations(id) ON DELETE CASCADE,
    user_id UUID NOT NULL
        REFERENCES tbl_users(id) ON DELETE CASCADE,
    status VARCHAR(30) NOT NULL DEFAULT 'active',
    joined_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE (organization_id, user_id),
    UNIQUE (id, organization_id)
);

CREATE TABLE tbl_roles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID REFERENCES tbl_organizations(id) ON DELETE CASCADE,
    name VARCHAR(100) NOT NULL,
    description TEXT,
    is_system BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE tbl_permissions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code VARCHAR(150) NOT NULL UNIQUE,
    description TEXT
);

CREATE TABLE tbl_role_permissions (
    role_id UUID NOT NULL
        REFERENCES tbl_roles(id) ON DELETE CASCADE,
    permission_id UUID NOT NULL
        REFERENCES tbl_permissions(id) ON DELETE CASCADE,
    PRIMARY KEY (role_id, permission_id)
);

CREATE TABLE tbl_member_roles (
    member_id UUID NOT NULL,
    role_id UUID NOT NULL REFERENCES tbl_roles(id) ON DELETE CASCADE,

    PRIMARY KEY (member_id, role_id),

    FOREIGN KEY (member_id)
        REFERENCES tbl_organization_members(id) ON DELETE CASCADE
);

CREATE TABLE tbl_organization_invitations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL
        REFERENCES tbl_organizations(id) ON DELETE CASCADE,
    email VARCHAR(255) NOT NULL,
    invited_by UUID NOT NULL REFERENCES tbl_users(id),
    role_id UUID REFERENCES tbl_roles(id),
    token_hash TEXT NOT NULL UNIQUE,
    status VARCHAR(30) NOT NULL DEFAULT 'pending',
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE tbl_teams (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL
        REFERENCES tbl_organizations(id) ON DELETE CASCADE,
    name VARCHAR(150) NOT NULL,
    description TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE (organization_id, name),
    UNIQUE (id, organization_id)
);

CREATE TABLE tbl_team_members (
    team_id UUID NOT NULL,
    member_id UUID NOT NULL,
    organization_id UUID NOT NULL,

    PRIMARY KEY (team_id, member_id),

    FOREIGN KEY (team_id, organization_id)
        REFERENCES tbl_teams(id, organization_id) ON DELETE CASCADE,

    FOREIGN KEY (member_id, organization_id)
        REFERENCES tbl_organization_members(id, organization_id) ON DELETE CASCADE
);

CREATE INDEX idx_refresh_tokens_user
ON tbl_refresh_tokens(user_id);

CREATE INDEX idx_refresh_tokens_expiry
ON tbl_refresh_tokens(expires_at);

CREATE INDEX idx_org_members_user
ON tbl_organization_members(user_id);

CREATE INDEX idx_org_members_org
ON tbl_organization_members(organization_id);

CREATE INDEX idx_roles_org
ON tbl_roles(organization_id);

CREATE INDEX idx_member_roles_role
ON tbl_member_roles(role_id);

CREATE INDEX idx_invitations_org
ON tbl_organization_invitations(organization_id);

CREATE INDEX idx_invitations_email
ON tbl_organization_invitations(email);

CREATE INDEX idx_teams_org
ON tbl_teams(organization_id);

CREATE INDEX idx_team_members_member
ON tbl_team_members(member_id);

-- +goose Down
DROP TABLE IF EXISTS tbl_team_members;
DROP TABLE IF EXISTS tbl_teams;
DROP TABLE IF EXISTS tbl_organization_invitations;
DROP TABLE IF EXISTS tbl_member_roles;
DROP TABLE IF EXISTS tbl_role_permissions;
DROP TABLE IF EXISTS tbl_permissions;
DROP TABLE IF EXISTS tbl_roles;
DROP TABLE IF EXISTS tbl_organization_members;
DROP TABLE IF EXISTS tbl_organizations;
DROP TABLE IF EXISTS tbl_refresh_tokens;
DROP TABLE IF EXISTS tbl_users;
