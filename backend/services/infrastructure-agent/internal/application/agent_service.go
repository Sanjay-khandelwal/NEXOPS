package application

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/infrastructure-agent/internal/domain"
)

type AgentRepository interface {
	Ping(ctx context.Context) error
	CreateEnrollment(ctx context.Context, ownerUserID, organizationID, name string, tokenHash []byte, expiresAt time.Time) error
	ReplaceEnrollment(ctx context.Context, ownerUserID, organizationID, name string, previousTokenHash, tokenHash []byte, expiresAt time.Time) error
	RedeemEnrollment(ctx context.Context, tokenHash, credentialHash []byte, runtime, version string, now time.Time) (domain.Agent, error)
	RecordHeartbeat(ctx context.Context, credentialHash []byte, version, runtimeStatus string, now time.Time) error
	ListAgents(ctx context.Context, ownerUserID string) ([]domain.Agent, error)
	RevokeAgent(ctx context.Context, ownerUserID, agentID string, now time.Time) (bool, error)
}

var (
	ErrInvalidAgentName          = errors.New("agent name is required and must be at most 128 characters")
	ErrInvalidOrganizationID     = errors.New("organization ID is required")
	ErrInvalidAgentRuntime       = errors.New("agent runtime is unsupported")
	ErrInvalidAgentRuntimeStatus = errors.New("agent runtime status is unsupported")
	ErrInvalidAgentVersion       = errors.New("agent version must be at most 128 characters")
)

type AgentService struct {
	repository       AgentRepository
	enrollmentTTL    time.Duration
	heartbeatTimeout time.Duration
}

func NewAgentService(repository AgentRepository, enrollmentTTL, heartbeatTimeout time.Duration) *AgentService {
	return &AgentService{
		repository:       repository,
		enrollmentTTL:    enrollmentTTL,
		heartbeatTimeout: heartbeatTimeout,
	}
}

func (s *AgentService) Ping(ctx context.Context) error {
	return s.repository.Ping(ctx)
}

func (s *AgentService) CreateEnrollment(ctx context.Context, ownerUserID, organizationID, name string) (string, time.Time, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 128 {
		return "", time.Time{}, ErrInvalidAgentName
	}
	if strings.TrimSpace(organizationID) == "" {
		return "", time.Time{}, ErrInvalidOrganizationID
	}

	token, err := randomToken()
	if err != nil {
		return "", time.Time{}, fmt.Errorf("generate enrollment token: %w", err)
	}
	expiresAt := time.Now().UTC().Add(s.enrollmentTTL)
	if err := s.repository.CreateEnrollment(ctx, ownerUserID, organizationID, name, tokenHash(token), expiresAt); err != nil {
		return "", time.Time{}, fmt.Errorf("create agent enrollment: %w", err)
	}
	return token, expiresAt, nil
}

func (s *AgentService) ReplaceEnrollment(
	ctx context.Context,
	ownerUserID, organizationID, name, previousToken string,
) (string, time.Time, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 128 {
		return "", time.Time{}, ErrInvalidAgentName
	}
	if strings.TrimSpace(organizationID) == "" {
		return "", time.Time{}, ErrInvalidOrganizationID
	}
	previousToken = strings.TrimSpace(previousToken)
	if previousToken == "" {
		return "", time.Time{}, domain.ErrEnrollmentRejected
	}

	token, err := randomToken()
	if err != nil {
		return "", time.Time{}, fmt.Errorf("generate enrollment token: %w", err)
	}
	expiresAt := time.Now().UTC().Add(s.enrollmentTTL)
	if err := s.repository.ReplaceEnrollment(
		ctx,
		ownerUserID,
		organizationID,
		name,
		tokenHash(previousToken),
		tokenHash(token),
		expiresAt,
	); err != nil {
		return "", time.Time{}, fmt.Errorf("replace agent enrollment: %w", err)
	}
	return token, expiresAt, nil
}

func (s *AgentService) Enroll(ctx context.Context, token, runtime, version string) (domain.Agent, string, error) {
	token = strings.TrimSpace(token)
	runtime = strings.ToLower(strings.TrimSpace(runtime))
	version = strings.TrimSpace(version)
	if token == "" {
		return domain.Agent{}, "", domain.ErrEnrollmentRejected
	}
	if runtime != "docker" && runtime != "kubernetes" {
		return domain.Agent{}, "", ErrInvalidAgentRuntime
	}
	if len(version) > 128 {
		return domain.Agent{}, "", ErrInvalidAgentVersion
	}

	credential, err := randomToken()
	if err != nil {
		return domain.Agent{}, "", fmt.Errorf("generate agent credential: %w", err)
	}
	agent, err := s.repository.RedeemEnrollment(
		ctx,
		tokenHash(token),
		tokenHash(credential),
		runtime,
		version,
		time.Now().UTC(),
	)
	if err != nil {
		return domain.Agent{}, "", err
	}
	return agent, credential, nil
}

func (s *AgentService) Heartbeat(ctx context.Context, credential, version, runtimeStatus string) error {
	credential = strings.TrimSpace(credential)
	version = strings.TrimSpace(version)
	runtimeStatus = strings.TrimSpace(runtimeStatus)
	if credential == "" {
		return domain.ErrAgentCredentialRejected
	}
	if len(version) > 128 {
		return ErrInvalidAgentVersion
	}
	if runtimeStatus != "connected" && runtimeStatus != "unreachable" {
		return ErrInvalidAgentRuntimeStatus
	}
	if err := s.repository.RecordHeartbeat(ctx, tokenHash(credential), version, runtimeStatus, time.Now().UTC()); err != nil {
		return err
	}
	return nil
}

func (s *AgentService) List(ctx context.Context, organizationID string) ([]domain.Agent, error) {
	agents, err := s.repository.ListAgents(ctx, organizationID)
	if err != nil {
		return nil, fmt.Errorf("list agents: %w", err)
	}
	now := time.Now().UTC()
	for i := range agents {
		switch {
		case agents[i].RevokedAt != nil:
			agents[i].Status = "revoked"
		case agents[i].LastSeenAt == nil:
			agents[i].Status = "pending"
		case now.Sub(*agents[i].LastSeenAt) <= s.heartbeatTimeout:
			agents[i].Status = "online"
		default:
			agents[i].Status = "offline"
		}
	}
	if agents == nil {
		return []domain.Agent{}, nil
	}
	return agents, nil
}

func (s *AgentService) Revoke(ctx context.Context, organizationID, agentID string) (bool, error) {
	revoked, err := s.repository.RevokeAgent(ctx, organizationID, agentID, time.Now().UTC())
	if err != nil {
		return false, fmt.Errorf("revoke agent: %w", err)
	}
	return revoked, nil
}

func randomToken() (string, error) {
	value := make([]byte, 32)
	if _, err := rand.Read(value); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(value), nil
}

func tokenHash(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}
