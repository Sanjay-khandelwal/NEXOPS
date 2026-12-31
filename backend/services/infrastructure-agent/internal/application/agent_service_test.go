package application

import (
	"bytes"
	"context"
	"errors"
	"math"
	"testing"
	"time"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/infrastructure-agent/internal/domain"
)

type agentRepositoryStub struct {
	enrollmentHash      []byte
	credentialHash      []byte
	ownerUserID         string
	organizationID      string
	agent               domain.Agent
	heartbeatContainers []domain.Container
	containerCredential domain.AgentCredential
}

func (r *agentRepositoryStub) CreateEnrollment(
	_ context.Context,
	ownerUserID, organizationID, _ string,
	tokenHash []byte,
	_ time.Time,
	containerControlEnabled bool,
) error {
	r.ownerUserID = ownerUserID
	r.organizationID = organizationID
	r.enrollmentHash = append([]byte(nil), tokenHash...)
	r.agent.ContainerControlEnabled = containerControlEnabled
	return nil
}

func (r *agentRepositoryStub) ReplaceEnrollment(
	_ context.Context,
	ownerUserID, organizationID, _ string,
	previousTokenHash, tokenHash []byte,
	_ time.Time,
	containerControlEnabled bool,
) error {
	if !bytes.Equal(previousTokenHash, r.enrollmentHash) {
		return domain.ErrEnrollmentRejected
	}
	r.ownerUserID = ownerUserID
	r.organizationID = organizationID
	r.enrollmentHash = append([]byte(nil), tokenHash...)
	r.agent.ContainerControlEnabled = containerControlEnabled
	return nil
}

func (r *agentRepositoryStub) Ping(context.Context) error {
	return nil
}

func (r *agentRepositoryStub) RedeemEnrollment(
	_ context.Context,
	enrollmentHash, credentialHash []byte,
	_, _ string,
	_ time.Time,
) (domain.Agent, error) {
	if !bytes.Equal(enrollmentHash, r.enrollmentHash) {
		return domain.Agent{}, domain.ErrEnrollmentRejected
	}
	r.credentialHash = append([]byte(nil), credentialHash...)
	return r.agent, nil
}

func (r *agentRepositoryStub) RecordHeartbeatWithInventory(
	_ context.Context,
	_ []byte,
	_, _ string,
	containers *[]domain.Container,
	_ time.Time,
) (domain.HeartbeatIdentity, error) {
	if containers != nil {
		r.heartbeatContainers = append([]domain.Container(nil), (*containers)...)
	}
	return domain.HeartbeatIdentity{OrganizationID: r.organizationID, AgentID: r.agent.ID}, nil
}

func (r *agentRepositoryStub) ListAgents(context.Context, string) ([]domain.Agent, error) {
	return []domain.Agent{r.agent}, nil
}

func (r *agentRepositoryStub) RevokeAgent(context.Context, string, string, time.Time) (bool, error) {
	return true, nil
}

func (r *agentRepositoryStub) SetContainerControlEnabled(
	_ context.Context,
	_, _ string,
	enabled bool,
) (bool, error) {
	r.agent.ContainerControlEnabled = enabled
	return true, nil
}

func (r *agentRepositoryStub) ResolveAgentCredential(context.Context, []byte) (domain.AgentCredential, error) {
	if r.containerCredential.AgentID == "" {
		return domain.AgentCredential{}, domain.ErrAgentCredentialRejected
	}
	return r.containerCredential, nil
}

func TestEnrollmentBindsAgentToUserAndOrganization(t *testing.T) {
	repository := &agentRepositoryStub{
		agent: domain.Agent{
			ID:              "agent-1",
			OrganizationID:  "org-1",
			CreatedByUserID: "user-1",
			Name:            "docker-host",
		},
	}
	service := NewAgentService(repository, 10*time.Minute, 2*time.Minute)

	enrollmentToken, expiresAt, err := service.CreateEnrollment(context.Background(), "user-1", "org-1", "docker-host", true)
	if err != nil {
		t.Fatal(err)
	}
	if repository.ownerUserID != "user-1" || repository.organizationID != "org-1" {
		t.Fatalf("enrollment owner/org = %q/%q", repository.ownerUserID, repository.organizationID)
	}
	if time.Until(expiresAt) <= 0 || time.Until(expiresAt) > 10*time.Minute {
		t.Fatalf("enrollment expiry is outside 10 minutes: %s", time.Until(expiresAt))
	}
	if bytes.Equal(repository.enrollmentHash, []byte(enrollmentToken)) {
		t.Fatal("repository stored the raw enrollment token")
	}

	agent, credential, err := service.Enroll(context.Background(), enrollmentToken, "docker", "v1")
	if err != nil {
		t.Fatal(err)
	}
	if agent.OrganizationID != "org-1" ||
		agent.CreatedByUserID != "user-1" ||
		!agent.ContainerControlEnabled {
		t.Fatalf("enrolled agent lost owner association: %+v", agent)
	}
	if credential == "" || bytes.Equal(repository.credentialHash, []byte(credential)) {
		t.Fatal("agent credential was not returned separately from its stored hash")
	}
}

func TestReplaceEnrollmentInvalidatesPreviousToken(t *testing.T) {
	repository := &agentRepositoryStub{}
	service := NewAgentService(repository, 10*time.Minute, 2*time.Minute)

	previousToken, _, err := service.CreateEnrollment(context.Background(), "user-1", "org-1", "docker-host", false)
	if err != nil {
		t.Fatal(err)
	}
	replacementToken, expiresAt, err := service.ReplaceEnrollment(
		context.Background(),
		"user-1",
		"org-1",
		"docker-host",
		previousToken,
		false,
	)
	if err != nil {
		t.Fatal(err)
	}
	if replacementToken == previousToken {
		t.Fatal("replacement enrollment token matches the previous token")
	}
	if time.Until(expiresAt) <= 0 || time.Until(expiresAt) > 10*time.Minute {
		t.Fatalf("replacement expiry is outside 10 minutes: %s", time.Until(expiresAt))
	}

	if _, _, err := service.ReplaceEnrollment(
		context.Background(),
		"user-1",
		"org-1",
		"docker-host",
		previousToken,
		false,
	); !errors.Is(err, domain.ErrEnrollmentRejected) {
		t.Fatalf("reusing previous token returned %v, want ErrEnrollmentRejected", err)
	}
	if _, _, err := service.Enroll(context.Background(), previousToken, "docker", "v1"); !errors.Is(err, domain.ErrEnrollmentRejected) {
		t.Fatalf("enrolling with previous token returned %v, want ErrEnrollmentRejected", err)
	}
	if _, _, err := service.Enroll(context.Background(), replacementToken, "docker", "v1"); err != nil {
		t.Fatalf("enrolling with replacement token failed: %v", err)
	}
}

func TestCreateEnrollmentRequiresOrganization(t *testing.T) {
	service := NewAgentService(&agentRepositoryStub{}, time.Minute, time.Minute)
	_, _, err := service.CreateEnrollment(context.Background(), "user-1", "", "docker-host", false)
	if !errors.Is(err, ErrInvalidOrganizationID) {
		t.Fatalf("error = %v, want ErrInvalidOrganizationID", err)
	}
}

func TestHeartbeatRequiresKnownRuntimeStatus(t *testing.T) {
	service := NewAgentService(&agentRepositoryStub{}, time.Minute, time.Minute)
	err := service.Heartbeat(context.Background(), "credential", "v1", "unknown", nil, nil)
	if !errors.Is(err, ErrInvalidAgentRuntimeStatus) {
		t.Fatalf("error = %v, want ErrInvalidAgentRuntimeStatus", err)
	}
}

func TestHeartbeatStoresContainerInventory(t *testing.T) {
	repository := &agentRepositoryStub{organizationID: "org-1"}
	service := NewAgentService(repository, time.Minute, time.Minute)
	updates, unsubscribe := service.SubscribeInventory("org-1")
	defer unsubscribe()
	containers := []domain.Container{{
		ID:        "container-1",
		Name:      "web",
		Image:     "nginx:latest",
		State:     "running",
		Status:    "Up 3 minutes",
		Ports:     []domain.ContainerPort{{PrivatePort: 80, PublicPort: 8080, Protocol: "tcp"}},
		StartedAt: "2026-01-01T00:00:00Z",
		Metrics: &domain.ContainerMetrics{
			CPU: &domain.CPUMetrics{
				Sampled:              true,
				UtilizationPercent:   2.5,
				OnlineCores:          8,
				UserTimeSeconds:      12.5,
				SystemTimeSeconds:    3.25,
				LimitAvailable:       true,
				ThrottlingAvailable:  true,
				Periods:              120,
				ThrottledPeriods:     12,
				ThrottledTimeSeconds: 0.75,
				ThrottledPercent:     10,
			},
			Memory:  &domain.MemoryMetrics{UsageBytes: 1024, LimitBytes: 4096},
			Network: &domain.NetworkMetrics{ReceivedBytes: 512, SentBytes: 256},
		},
	}}
	restartCount := 2
	cpuLimit := 1.5
	containers[0].RestartCount = &restartCount
	containers[0].Metrics.CPU.LimitCores = &cpuLimit

	if err := service.Heartbeat(context.Background(), "credential", "v1", "connected", &containers, nil); err != nil {
		t.Fatal(err)
	}
	if len(repository.heartbeatContainers) != 1 || repository.heartbeatContainers[0].Name != "web" {
		t.Fatalf("stored containers = %+v", repository.heartbeatContainers)
	}
	stored := repository.heartbeatContainers[0]
	if stored.Metrics == nil || stored.Metrics.CPU == nil ||
		stored.Metrics.CPU.UtilizationPercent != 2.5 ||
		stored.Metrics.Memory == nil || stored.Metrics.Memory.UsageBytes != 1024 ||
		len(stored.Ports) != 1 ||
		stored.Ports[0].PublicPort != 8080 || stored.RestartCount == nil || *stored.RestartCount != 2 {
		t.Fatalf("stored monitoring data = %+v", stored)
	}
	if stored.Metrics.CPU.UserTimeSeconds != 12.5 ||
		stored.Metrics.CPU.SystemTimeSeconds != 3.25 ||
		stored.Metrics.CPU.LimitCores == nil ||
		*stored.Metrics.CPU.LimitCores != 1.5 ||
		!stored.Metrics.CPU.ThrottlingAvailable ||
		stored.Metrics.CPU.ThrottledPercent != 10 {
		t.Fatalf("stored CPU monitoring data = %+v", stored)
	}
	select {
	case <-updates:
	case <-time.After(time.Second):
		t.Fatal("inventory update was not published to organization subscribers")
	}
}

func TestHeartbeatPublishesAuthenticatedContainerEvent(t *testing.T) {
	repository := &agentRepositoryStub{
		organizationID: "org-1",
		agent:          domain.Agent{ID: "agent-1"},
	}
	service := NewAgentService(repository, time.Minute, time.Minute)
	updates, unsubscribe := service.SubscribeContainerEvents("org-1")
	defer unsubscribe()
	event := &domain.ContainerEvent{
		Action:        "stop",
		ContainerID:   "container-1",
		ContainerName: "web",
		OccurredAt:    time.Date(2026, time.December, 31, 6, 0, 0, 0, time.UTC),
	}

	if err := service.Heartbeat(context.Background(), "credential", "v1", "connected", nil, event); err != nil {
		t.Fatal(err)
	}
	select {
	case got := <-updates:
		if got.AgentID != "agent-1" || got.Action != "stop" || got.ContainerID != "container-1" {
			t.Fatalf("published event = %+v", got)
		}
	case <-time.After(time.Second):
		t.Fatal("container event was not published")
	}
}

func TestHeartbeatRejectsInvalidContainerEvent(t *testing.T) {
	service := NewAgentService(&agentRepositoryStub{}, time.Minute, time.Minute)
	event := &domain.ContainerEvent{
		Action:      "exec_start",
		ContainerID: "container-1",
		OccurredAt:  time.Now().UTC(),
	}
	err := service.Heartbeat(context.Background(), "credential", "v1", "connected", nil, event)
	if !errors.Is(err, ErrInvalidContainerEvent) {
		t.Fatalf("error = %v, want ErrInvalidContainerEvent", err)
	}
}

func TestContainerActionRequiresEnabledOnlineAgentAndReturnsResult(t *testing.T) {
	lastSeen := time.Now().UTC()
	repository := &agentRepositoryStub{
		organizationID: "org-1",
		agent: domain.Agent{
			ID:                      "agent-1",
			OrganizationID:          "org-1",
			RuntimeStatus:           "connected",
			ContainerControlEnabled: true,
			LastSeenAt:              &lastSeen,
			Containers:              []domain.Container{{ID: "container-1", State: "running"}},
		},
		containerCredential: domain.AgentCredential{
			AgentID:                 "agent-1",
			OrganizationID:          "org-1",
			ContainerControlEnabled: true,
		},
	}
	service := NewAgentService(repository, time.Minute, time.Minute)
	actionResult := make(chan error, 1)
	go func() {
		actionResult <- service.ExecuteContainerAction(
			context.Background(),
			"org-1",
			"agent-1",
			"container-1",
			"restart",
		)
	}()

	command, err := service.NextContainerCommand(context.Background(), "agent-credential")
	if err != nil {
		t.Fatal(err)
	}
	if command == nil || command.ContainerID != "container-1" || command.Action != "restart" {
		t.Fatalf("container command = %+v", command)
	}
	if err := service.CompleteContainerCommand(
		context.Background(),
		"agent-credential",
		command.ID,
		domain.ContainerCommandResult{Success: true},
	); err != nil {
		t.Fatal(err)
	}
	if err := <-actionResult; err != nil {
		t.Fatalf("container action failed: %v", err)
	}
}

func TestContainerActionRejectsDisabledPermission(t *testing.T) {
	lastSeen := time.Now().UTC()
	repository := &agentRepositoryStub{
		organizationID: "org-1",
		agent: domain.Agent{
			ID:             "agent-1",
			OrganizationID: "org-1",
			RuntimeStatus:  "connected",
			LastSeenAt:     &lastSeen,
			Containers:     []domain.Container{{ID: "container-1"}},
		},
	}
	service := NewAgentService(repository, time.Minute, time.Minute)
	err := service.ExecuteContainerAction(
		context.Background(),
		"org-1",
		"agent-1",
		"container-1",
		"remove",
	)
	if !errors.Is(err, ErrContainerControlDisabled) {
		t.Fatalf("error = %v, want ErrContainerControlDisabled", err)
	}
}

func TestContainerLogsAreAvailableWithoutLifecyclePermission(t *testing.T) {
	lastSeen := time.Now().UTC()
	repository := &agentRepositoryStub{
		organizationID: "org-1",
		agent: domain.Agent{
			ID:             "agent-1",
			OrganizationID: "org-1",
			RuntimeStatus:  "connected",
			LastSeenAt:     &lastSeen,
			Containers:     []domain.Container{{ID: "container-1"}},
		},
		containerCredential: domain.AgentCredential{
			AgentID: "agent-1",
		},
	}
	service := NewAgentService(repository, time.Minute, time.Minute)
	logResult := make(chan struct {
		logs string
		err  error
	}, 1)
	go func() {
		logs, err := service.FetchContainerLogs(
			context.Background(),
			"org-1",
			"agent-1",
			"container-1",
		)
		logResult <- struct {
			logs string
			err  error
		}{logs: logs, err: err}
	}()

	command, err := service.NextContainerCommand(context.Background(), "agent-credential")
	if err != nil {
		t.Fatal(err)
	}
	if command == nil || command.Action != "logs" || command.Tail != 100 {
		t.Fatalf("container log command = %+v", command)
	}
	if err := service.CompleteContainerCommand(
		context.Background(),
		"agent-credential",
		command.ID,
		domain.ContainerCommandResult{Success: true, Output: "recent logs"},
	); err != nil {
		t.Fatal(err)
	}
	result := <-logResult
	if result.err != nil || result.logs != "recent logs" {
		t.Fatalf("logs=%q error=%v", result.logs, result.err)
	}
}

func TestHeartbeatRejectsInvalidContainerPort(t *testing.T) {
	service := NewAgentService(&agentRepositoryStub{}, time.Minute, time.Minute)
	containers := []domain.Container{{
		ID:    "container-1",
		Ports: []domain.ContainerPort{{PrivatePort: 80, Protocol: "invalid"}},
	}}

	err := service.Heartbeat(context.Background(), "credential", "v1", "connected", &containers, nil)
	if !errors.Is(err, ErrInvalidContainerInventory) {
		t.Fatalf("error = %v, want ErrInvalidContainerInventory", err)
	}
}

func TestHeartbeatRejectsInvalidNestedCPUMetrics(t *testing.T) {
	service := NewAgentService(&agentRepositoryStub{}, time.Minute, time.Minute)
	containers := []domain.Container{{
		ID: "container-1",
		Metrics: &domain.ContainerMetrics{
			CPU: &domain.CPUMetrics{Sampled: true, UtilizationPercent: math.NaN()},
		},
	}}

	err := service.Heartbeat(context.Background(), "credential", "v1", "connected", &containers, nil)
	if !errors.Is(err, ErrInvalidContainerInventory) {
		t.Fatalf("error = %v, want ErrInvalidContainerInventory", err)
	}
}

func TestHeartbeatRejectsOversizedContainerInventory(t *testing.T) {
	service := NewAgentService(&agentRepositoryStub{}, time.Minute, time.Minute)
	containers := make([]domain.Container, maxReportedContainers+1)

	err := service.Heartbeat(context.Background(), "credential", "v1", "connected", &containers, nil)
	if !errors.Is(err, ErrInvalidContainerInventory) {
		t.Fatalf("error = %v, want ErrInvalidContainerInventory", err)
	}
}

func TestListReturnsNonNilAndStatus(t *testing.T) {
	lastSeen := time.Now().UTC()
	repository := &agentRepositoryStub{
		agent: domain.Agent{
			ID:         "agent-1",
			LastSeenAt: &lastSeen,
		},
	}
	service := NewAgentService(repository, time.Minute, 2*time.Minute)

	agents, err := service.List(context.Background(), "org-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(agents) != 1 || agents[0].Status != "online" {
		t.Fatalf("agents = %+v, want one online agent", agents)
	}

	repository.agent.LastSeenAt = nil
	agents, err = service.List(context.Background(), "org-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(agents) != 1 || agents[0].Status != "pending" {
		t.Fatalf("agents = %+v, want one pending agent", agents)
	}
}
