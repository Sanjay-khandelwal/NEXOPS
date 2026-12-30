package domain

import (
	"errors"
	"time"
)

var (
	ErrEnrollmentRejected      = errors.New("enrollment token is invalid, expired, or used")
	ErrAgentCredentialRejected = errors.New("agent credential is invalid or revoked")
	ErrInvalidUserIdentity     = errors.New("identity service rejected user access token")
)

type Agent struct {
	ID                   string      `json:"id"`
	OrganizationID       string      `json:"organization_id"`
	CreatedByUserID      string      `json:"created_by_user_id"`
	Name                 string      `json:"name"`
	Runtime              string      `json:"runtime"`
	RuntimeStatus        string      `json:"runtime_status"`
	Version              string      `json:"version"`
	Status               string      `json:"status"`
	LastSeenAt           *time.Time  `json:"last_seen_at,omitempty"`
	CreatedAt            time.Time   `json:"created_at"`
	RevokedAt            *time.Time  `json:"revoked_at,omitempty"`
	Containers           []Container `json:"containers"`
	ContainerInventoryAt *time.Time  `json:"container_inventory_at,omitempty"`
}
