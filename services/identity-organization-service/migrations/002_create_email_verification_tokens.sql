-- +goose Up
CREATE TABLE tbl_email_verification_tokens (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL UNIQUE REFERENCES tbl_users(id) ON DELETE CASCADE,
    token_hash TEXT NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_email_verification_tokens_expiry
ON tbl_email_verification_tokens(expires_at);

-- +goose Down
DROP TABLE IF EXISTS tbl_email_verification_tokens;
