package application

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"strings"
	"sync"
	"time"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/infrastructure-agent/internal/domain"
)

type AgentRepository interface {
	Ping(ctx context.Context) error
	CreateEnrollment(ctx context.Context, ownerUserID, organizationID, name string, tokenHash []byte, expiresAt time.Time, containerControlEnabled bool) error
	ReplaceEnrollment(ctx context.Context, ownerUserID, organizationID, name string, previousTokenHash, tokenHash []byte, expiresAt time.Time, containerControlEnabled bool) error
	RedeemEnrollment(ctx context.Context, tokenHash, credentialHash []byte, runtime, version string, now time.Time) (domain.Agent, error)
	RecordHeartbeatWithInventory(
		ctx context.Context,
		credentialHash []byte,
		version, runtimeStatus string,
		containers *[]domain.Container,
		now time.Time,
	) (domain.HeartbeatIdentity, error)
	ListAgents(ctx context.Context, ownerUserID string) ([]domain.Agent, error)
	RevokeAgent(ctx context.Context, ownerUserID, agentID string, now time.Time) (bool, error)
	SetContainerControlEnabled(ctx context.Context, organizationID, agentID string, enabled bool) (bool, error)
	ResolveAgentCredential(ctx context.Context, credentialHash []byte) (domain.AgentCredential, error)
}

var (
	ErrInvalidAgentName          = errors.New("agent name is required and must be at most 128 characters")
	ErrInvalidOrganizationID     = errors.New("organization ID is required")
	ErrInvalidAgentRuntime       = errors.New("agent runtime is unsupported")
	ErrInvalidAgentRuntimeStatus = errors.New("agent runtime status is unsupported")
	ErrInvalidAgentVersion       = errors.New("agent version must be at most 128 characters")
	ErrInvalidContainerInventory = errors.New("container inventory is invalid or too large")
	ErrInvalidContainerEvent     = errors.New("container event is invalid")
)

const maxReportedContainers = 1000
const maxContainerEventQueue = 128

type AgentService struct {
	repository       AgentRepository
	enrollmentTTL    time.Duration
	heartbeatTimeout time.Duration
	subscriberMu     sync.Mutex
	subscribers      map[string]map[chan struct{}]struct{}
	eventSubscribers map[string]map[chan domain.ContainerEvent]struct{}
	commandMu        sync.Mutex
	commandQueues    map[string][]domain.ContainerCommand
	commandWakeups   map[string]chan struct{}
	pendingCommands  map[string]pendingContainerCommand
}

func NewAgentService(repository AgentRepository, enrollmentTTL, heartbeatTimeout time.Duration) *AgentService {
	return &AgentService{
		repository:       repository,
		enrollmentTTL:    enrollmentTTL,
		heartbeatTimeout: heartbeatTimeout,
		subscribers:      make(map[string]map[chan struct{}]struct{}),
		eventSubscribers: make(map[string]map[chan domain.ContainerEvent]struct{}),
		commandQueues:    make(map[string][]domain.ContainerCommand),
		commandWakeups:   make(map[string]chan struct{}),
		pendingCommands:  make(map[string]pendingContainerCommand),
	}
}

func (s *AgentService) Ping(ctx context.Context) error {
	return s.repository.Ping(ctx)
}

func (s *AgentService) CreateEnrollment(
	ctx context.Context,
	ownerUserID, organizationID, name string,
	containerControlEnabled bool,
) (string, time.Time, error) {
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
	if err := s.repository.CreateEnrollment(
		ctx,
		ownerUserID,
		organizationID,
		name,
		tokenHash(token),
		expiresAt,
		containerControlEnabled,
	); err != nil {
		return "", time.Time{}, fmt.Errorf("create agent enrollment: %w", err)
	}
	return token, expiresAt, nil
}

func (s *AgentService) ReplaceEnrollment(
	ctx context.Context,
	ownerUserID, organizationID, name, previousToken string,
	containerControlEnabled bool,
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
		containerControlEnabled,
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

func (s *AgentService) Heartbeat(
	ctx context.Context,
	credential, version, runtimeStatus string,
	containers *[]domain.Container,
	event *domain.ContainerEvent,
) error {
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
	if containers != nil {
		if err := validateContainerInventory(*containers); err != nil {
			return err
		}
	}
	if event != nil {
		if err := validateContainerEvent(event); err != nil {
			return err
		}
	}
	identity, err := s.repository.RecordHeartbeatWithInventory(
		ctx,
		tokenHash(credential),
		version,
		runtimeStatus,
		containers,
		time.Now().UTC(),
	)
	if err != nil {
		return err
	}
	if containers != nil {
		s.notifyInventorySubscribers(identity.OrganizationID)
	}
	if event != nil {
		event.AgentID = identity.AgentID
		s.notifyContainerEventSubscribers(identity.OrganizationID, *event)
	}
	return nil
}

func (s *AgentService) SubscribeInventory(organizationID string) (<-chan struct{}, func()) {
	updates := make(chan struct{}, 1)
	s.subscriberMu.Lock()
	if s.subscribers[organizationID] == nil {
		s.subscribers[organizationID] = make(map[chan struct{}]struct{})
	}
	s.subscribers[organizationID][updates] = struct{}{}
	s.subscriberMu.Unlock()

	var once sync.Once
	unsubscribe := func() {
		once.Do(func() {
			s.subscriberMu.Lock()
			delete(s.subscribers[organizationID], updates)
			if len(s.subscribers[organizationID]) == 0 {
				delete(s.subscribers, organizationID)
			}
			close(updates)
			s.subscriberMu.Unlock()
		})
	}
	return updates, unsubscribe
}

func (s *AgentService) SubscribeContainerEvents(organizationID string) (<-chan domain.ContainerEvent, func()) {
	updates := make(chan domain.ContainerEvent, maxContainerEventQueue)
	s.subscriberMu.Lock()
	if s.eventSubscribers[organizationID] == nil {
		s.eventSubscribers[organizationID] = make(map[chan domain.ContainerEvent]struct{})
	}
	s.eventSubscribers[organizationID][updates] = struct{}{}
	s.subscriberMu.Unlock()

	var once sync.Once
	unsubscribe := func() {
		once.Do(func() {
			s.subscriberMu.Lock()
			delete(s.eventSubscribers[organizationID], updates)
			if len(s.eventSubscribers[organizationID]) == 0 {
				delete(s.eventSubscribers, organizationID)
			}
			close(updates)
			s.subscriberMu.Unlock()
		})
	}
	return updates, unsubscribe
}

func (s *AgentService) notifyInventorySubscribers(organizationID string) {
	s.subscriberMu.Lock()
	defer s.subscriberMu.Unlock()
	for updates := range s.subscribers[organizationID] {
		select {
		case updates <- struct{}{}:
		default:
		}
	}
}

func (s *AgentService) notifyContainerEventSubscribers(organizationID string, event domain.ContainerEvent) {
	s.subscriberMu.Lock()
	defer s.subscriberMu.Unlock()
	for updates := range s.eventSubscribers[organizationID] {
		select {
		case updates <- event:
		default:
			slog.Warn("container event subscriber queue is full; live activity event was dropped",
				"organization_id", organizationID,
				"agent_id", event.AgentID,
				"container_id", event.ContainerID,
				"action", event.Action,
			)
		}
	}
}

func validateContainerEvent(event *domain.ContainerEvent) error {
	if strings.TrimSpace(event.Action) == "" ||
		len(event.Action) > 128 ||
		strings.TrimSpace(event.ContainerID) == "" ||
		len(event.ContainerID) > 256 ||
		len(event.ContainerName) > 512 ||
		event.OccurredAt.IsZero() {
		return ErrInvalidContainerEvent
	}
	switch {
	case event.Action == "create",
		event.Action == "start",
		event.Action == "stop",
		event.Action == "die",
		event.Action == "destroy",
		event.Action == "rename",
		event.Action == "restart",
		event.Action == "pause",
		event.Action == "unpause",
		event.Action == "update",
		event.Action == "kill",
		event.Action == "oom",
		strings.HasPrefix(event.Action, "health_status:"):
		return nil
	default:
		return ErrInvalidContainerEvent
	}
}

func validateContainerInventory(containers []domain.Container) error {
	if len(containers) > maxReportedContainers {
		return ErrInvalidContainerInventory
	}
	for _, container := range containers {
		if strings.TrimSpace(container.ID) == "" ||
			len(container.ID) > 256 ||
			len(container.Name) > 512 ||
			len(container.Image) > 1024 ||
			len(container.State) > 128 ||
			len(container.Status) > 512 ||
			len(container.HealthStatus) > 128 ||
			len(container.Ports) > 128 {
			return ErrInvalidContainerInventory
		}
		if !validContainerMetrics(container.Metrics) {
			return ErrInvalidContainerInventory
		}
		if container.RestartCount != nil && *container.RestartCount < 0 {
			return ErrInvalidContainerInventory
		}
		for _, port := range container.Ports {
			if len(port.IP) > 128 || len(port.Protocol) > 8 ||
				port.PrivatePort == 0 ||
				(port.Protocol != "tcp" && port.Protocol != "udp" && port.Protocol != "sctp") {
				return ErrInvalidContainerInventory
			}
		}
	}
	return nil
}

func validContainerMetrics(metrics *domain.ContainerMetrics) bool {
	if metrics == nil {
		return true
	}
	cpu := metrics.CPU
	if cpu != nil && (cpu.OnlineCores < 0 ||
		!validNonNegativeFinite(cpu.UtilizationPercent) ||
		!validNonNegativeFinite(cpu.UserTimeSeconds) ||
		!validNonNegativeFinite(cpu.SystemTimeSeconds) ||
		!validNonNegativeFinite(cpu.ThrottledTimeSeconds) ||
		!validNonNegativeFinite(cpu.ThrottledPercent) ||
		cpu.ThrottledPercent > 100) {
		return false
	}
	if cpu != nil && cpu.LimitCores != nil &&
		(*cpu.LimitCores <= 0 || !validNonNegativeFinite(*cpu.LimitCores)) {
		return false
	}
	if metrics.Network != nil {
		if len(metrics.Network.Interfaces) > 128 {
			return false
		}
		for _, network := range metrics.Network.Interfaces {
			if strings.TrimSpace(network.Name) == "" || len(network.Name) > 128 {
				return false
			}
		}
	}
	return true
}

func validNonNegativeFinite(value float64) bool {
	return value >= 0 && !math.IsNaN(value) && !math.IsInf(value, 0)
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
	if revoked {
		s.cancelContainerCommands(agentID)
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
