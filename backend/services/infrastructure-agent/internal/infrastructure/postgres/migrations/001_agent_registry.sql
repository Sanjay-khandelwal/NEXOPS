CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE agent_enrollment_tokens (
    token_hash BYTEA PRIMARY KEY,
    owner_user_id UUID NOT NULL,
    organization_id UUID NOT NULL,
    agent_name VARCHAR(128) NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    redeemed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_agent_enrollments_expiry
    ON agent_enrollment_tokens (expires_at);

CREATE TABLE managed_agents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_user_id UUID NOT NULL,
    organization_id UUID NOT NULL,
    name VARCHAR(128) NOT NULL,
    runtime VARCHAR(32) NOT NULL,
    runtime_status VARCHAR(32) NOT NULL DEFAULT 'unknown',
    version VARCHAR(128) NOT NULL,
    credential_hash BYTEA NOT NULL UNIQUE,
    last_seen_at TIMESTAMPTZ,
    revoked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_managed_agents_owner
    ON managed_agents (organization_id, created_at DESC);
