package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/infrastructure-agent/internal/domain"
)

type AgentRepository struct {
	db *sql.DB
}

func NewAgentRepository(db *sql.DB) *AgentRepository {
	return &AgentRepository{db: db}
}

func (r *AgentRepository) Ping(ctx context.Context) error {
	return r.db.PingContext(ctx)
}

func (r *AgentRepository) CreateEnrollment(
	ctx context.Context,
	ownerUserID, organizationID, name string,
	tokenHash []byte,
	expiresAt time.Time,
	containerControlEnabled bool,
) error {
	_, err := r.db.ExecContext(ctx, `
		DELETE FROM agent_enrollment_tokens
		WHERE expires_at <= NOW() OR redeemed_at IS NOT NULL
	`)
	if err != nil {
		return fmt.Errorf("clean expired enrollment tokens: %w", err)
	}

	_, err = r.db.ExecContext(ctx, `
		INSERT INTO agent_enrollment_tokens
			(token_hash, owner_user_id, organization_id, agent_name, expires_at, container_control_enabled)
		VALUES ($1, $2::uuid, $3::uuid, $4, $5, $6)
	`, tokenHash, ownerUserID, organizationID, name, expiresAt, containerControlEnabled)
	if err != nil {
		return fmt.Errorf("store enrollment token: %w", err)
	}
	return nil
}

func (r *AgentRepository) ReplaceEnrollment(
	ctx context.Context,
	ownerUserID, organizationID, name string,
	previousTokenHash, tokenHash []byte,
	expiresAt time.Time,
	containerControlEnabled bool,
) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin enrollment replacement: %w", err)
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx, `
		DELETE FROM agent_enrollment_tokens
		WHERE token_hash = $1
			AND owner_user_id = $2::uuid
			AND organization_id = $3::uuid
			AND agent_name = $4
			AND redeemed_at IS NULL
	`, previousTokenHash, ownerUserID, organizationID, name)
	if err != nil {
		return fmt.Errorf("invalidate previous enrollment token: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("read previous enrollment result: %w", err)
	}
	if rows != 1 {
		return domain.ErrEnrollmentRejected
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO agent_enrollment_tokens
			(token_hash, owner_user_id, organization_id, agent_name, expires_at, container_control_enabled)
		VALUES ($1, $2::uuid, $3::uuid, $4, $5, $6)
	`, tokenHash, ownerUserID, organizationID, name, expiresAt, containerControlEnabled)
	if err != nil {
		return fmt.Errorf("store replacement enrollment token: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit enrollment replacement: %w", err)
	}
	return nil
}

func (r *AgentRepository) RedeemEnrollment(
	ctx context.Context,
	enrollmentHash, credentialHash []byte,
	runtime, version string,
	now time.Time,
) (domain.Agent, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Agent{}, fmt.Errorf("begin agent enrollment: %w", err)
	}
	defer tx.Rollback()

	var ownerUserID, organizationID, name string
	var containerControlEnabled bool
	err = tx.QueryRowContext(ctx, `
		UPDATE agent_enrollment_tokens
		SET redeemed_at = $2
		WHERE token_hash = $1 AND redeemed_at IS NULL AND expires_at > $2
		RETURNING owner_user_id::text, organization_id::text, agent_name, container_control_enabled
	`, enrollmentHash, now).Scan(&ownerUserID, &organizationID, &name, &containerControlEnabled)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Agent{}, domain.ErrEnrollmentRejected
	}
	if err != nil {
		return domain.Agent{}, fmt.Errorf("redeem enrollment token: %w", err)
	}

	var agent domain.Agent
	err = tx.QueryRowContext(ctx, `
		INSERT INTO managed_agents
			(owner_user_id, organization_id, name, runtime, version, credential_hash, created_at, container_control_enabled)
		VALUES ($1::uuid, $2::uuid, $3, $4, $5, $6, $7, $8)
		RETURNING id::text, organization_id::text, owner_user_id::text, name, runtime, version, created_at, container_control_enabled
	`, ownerUserID, organizationID, name, runtime, version, credentialHash, now, containerControlEnabled).Scan(
		&agent.ID,
		&agent.OrganizationID,
		&agent.CreatedByUserID,
		&agent.Name,
		&agent.Runtime,
		&agent.Version,
		&agent.CreatedAt,
		&agent.ContainerControlEnabled,
	)
	if err != nil {
		return domain.Agent{}, fmt.Errorf("create managed agent: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return domain.Agent{}, fmt.Errorf("commit agent enrollment: %w", err)
	}
	return agent, nil
}

func (r *AgentRepository) RecordHeartbeatWithInventory(
	ctx context.Context,
	credentialHash []byte,
	version, runtimeStatus string,
	containers *[]domain.Container,
	now time.Time,
) (domain.HeartbeatIdentity, error) {
	var inventoryJSON []byte
	if containers != nil {
		var err error
		inventoryJSON, err = json.Marshal(*containers)
		if err != nil {
			return domain.HeartbeatIdentity{}, fmt.Errorf("encode container inventory: %w", err)
		}
	}

	var identity domain.HeartbeatIdentity
	err := r.db.QueryRowContext(ctx, `
		UPDATE managed_agents
		SET version = $2,
			runtime_status = $3,
			last_seen_at = $5,
			container_inventory = COALESCE($4::jsonb, container_inventory),
			container_inventory_at = CASE
				WHEN $4::jsonb IS NULL THEN container_inventory_at
				ELSE $5
			END
		WHERE credential_hash = $1 AND revoked_at IS NULL
		RETURNING organization_id::text, id::text
	`, credentialHash, version, runtimeStatus, inventoryJSON, now).Scan(
		&identity.OrganizationID,
		&identity.AgentID,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.HeartbeatIdentity{}, domain.ErrAgentCredentialRejected
		}
		return domain.HeartbeatIdentity{}, fmt.Errorf("record agent heartbeat: %w", err)
	}
	return identity, nil
}

func (r *AgentRepository) ListAgents(ctx context.Context, organizationID string) ([]domain.Agent, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT
			id::text, organization_id::text, owner_user_id::text, name, runtime,
			runtime_status, version, last_seen_at, created_at, revoked_at,
			container_inventory, container_inventory_at, container_control_enabled
		FROM managed_agents
		WHERE organization_id = $1::uuid
		ORDER BY created_at DESC
	`, organizationID)
	if err != nil {
		return nil, fmt.Errorf("query managed agents: %w", err)
	}
	defer rows.Close()

	agents := make([]domain.Agent, 0)
	for rows.Next() {
		var agent domain.Agent
		var lastSeenAt, revokedAt sql.NullTime
		var containerInventory []byte
		var containerInventoryAt sql.NullTime
		if err := rows.Scan(
			&agent.ID,
			&agent.OrganizationID,
			&agent.CreatedByUserID,
			&agent.Name,
			&agent.Runtime,
			&agent.RuntimeStatus,
			&agent.Version,
			&lastSeenAt,
			&agent.CreatedAt,
			&revokedAt,
			&containerInventory,
			&containerInventoryAt,
			&agent.ContainerControlEnabled,
		); err != nil {
			return nil, fmt.Errorf("scan managed agent: %w", err)
		}
		if err := json.Unmarshal(containerInventory, &agent.Containers); err != nil {
			return nil, fmt.Errorf("decode container inventory for agent %q: %w", agent.ID, err)
		}
		if agent.Containers == nil {
			agent.Containers = []domain.Container{}
		}
		if lastSeenAt.Valid {
			value := lastSeenAt.Time
			agent.LastSeenAt = &value
		}
		if revokedAt.Valid {
			value := revokedAt.Time
			agent.RevokedAt = &value
		}
		if containerInventoryAt.Valid {
			value := containerInventoryAt.Time
			agent.ContainerInventoryAt = &value
		}
		agents = append(agents, agent)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate managed agents: %w", err)
	}
	return agents, nil
}

func (r *AgentRepository) SetContainerControlEnabled(
	ctx context.Context,
	organizationID, agentID string,
	enabled bool,
) (bool, error) {
	result, err := r.db.ExecContext(ctx, `
		UPDATE managed_agents
		SET container_control_enabled = $3
		WHERE id::text = $1 AND organization_id = $2::uuid AND revoked_at IS NULL
	`, agentID, organizationID, enabled)
	if err != nil {
		return false, fmt.Errorf("update agent container control permission: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("read container control permission update result: %w", err)
	}
	return rows > 0, nil
}

func (r *AgentRepository) ResolveAgentCredential(
	ctx context.Context,
	credentialHash []byte,
) (domain.AgentCredential, error) {
	var credential domain.AgentCredential
	err := r.db.QueryRowContext(ctx, `
		SELECT id::text, organization_id::text, container_control_enabled
		FROM managed_agents
		WHERE credential_hash = $1 AND revoked_at IS NULL
	`, credentialHash).Scan(
		&credential.AgentID,
		&credential.OrganizationID,
		&credential.ContainerControlEnabled,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.AgentCredential{}, domain.ErrAgentCredentialRejected
		}
		return domain.AgentCredential{}, fmt.Errorf("resolve agent credential: %w", err)
	}
	return credential, nil
}

func (r *AgentRepository) RevokeAgent(ctx context.Context, organizationID, agentID string, now time.Time) (bool, error) {
	result, err := r.db.ExecContext(ctx, `
		UPDATE managed_agents
		SET revoked_at = $3
		WHERE id::text = $1 AND organization_id = $2::uuid AND revoked_at IS NULL
	`, agentID, organizationID, now)
	if err != nil {
		return false, fmt.Errorf("revoke managed agent: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("read revoke result: %w", err)
	}
	return rows > 0, nil
}
