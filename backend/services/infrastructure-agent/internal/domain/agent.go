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
	ID                      string      `json:"id"`
	OrganizationID          string      `json:"organization_id"`
	CreatedByUserID         string      `json:"created_by_user_id"`
	Name                    string      `json:"name"`
	Runtime                 string      `json:"runtime"`
	RuntimeStatus           string      `json:"runtime_status"`
	Version                 string      `json:"version"`
	Status                  string      `json:"status"`
	LastSeenAt              *time.Time  `json:"last_seen_at,omitempty"`
	CreatedAt               time.Time   `json:"created_at"`
	RevokedAt               *time.Time  `json:"revoked_at,omitempty"`
	Containers              []Container `json:"containers"`
	ContainerInventoryAt    *time.Time  `json:"container_inventory_at,omitempty"`
	ContainerControlEnabled bool        `json:"container_control_enabled"`
}

type HeartbeatIdentity struct {
	OrganizationID string
	AgentID        string
}

type ContainerEvent struct {
	AgentID       string    `json:"agent_id"`
	Action        string    `json:"action"`
	ContainerID   string    `json:"container_id"`
	ContainerName string    `json:"container_name,omitempty"`
	OccurredAt    time.Time `json:"occurred_at"`
}

type AgentCredential struct {
	AgentID                 string
	OrganizationID          string
	ContainerControlEnabled bool
}

type ContainerCommand struct {
	ID          string `json:"id"`
	ContainerID string `json:"container_id"`
	Action      string `json:"action"`
	Tail        int    `json:"tail,omitempty"`
}

type ContainerCommandResult struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
	Output  string `json:"output,omitempty"`
}
