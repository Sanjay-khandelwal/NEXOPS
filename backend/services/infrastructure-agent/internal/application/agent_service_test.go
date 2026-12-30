package application

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/infrastructure-agent/internal/domain"
)

type agentRepositoryStub struct {
	enrollmentHash []byte
	credentialHash []byte
	ownerUserID    string
	organizationID string
	agent          domain.Agent
}

func (r *agentRepositoryStub) CreateEnrollment(
	_ context.Context,
	ownerUserID, organizationID, _ string,
	tokenHash []byte,
	_ time.Time,
) error {
	r.ownerUserID = ownerUserID
	r.organizationID = organizationID
	r.enrollmentHash = append([]byte(nil), tokenHash...)
	return nil
}

func (r *agentRepositoryStub) ReplaceEnrollment(
	_ context.Context,
	ownerUserID, organizationID, _ string,
	previousTokenHash, tokenHash []byte,
	_ time.Time,
) error {
	if !bytes.Equal(previousTokenHash, r.enrollmentHash) {
		return domain.ErrEnrollmentRejected
	}
	r.ownerUserID = ownerUserID
	r.organizationID = organizationID
	r.enrollmentHash = append([]byte(nil), tokenHash...)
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

func (r *agentRepositoryStub) RecordHeartbeat(context.Context, []byte, string, string, time.Time) error {
	return nil
}

func (r *agentRepositoryStub) ListAgents(context.Context, string) ([]domain.Agent, error) {
	return []domain.Agent{r.agent}, nil
}

func (r *agentRepositoryStub) RevokeAgent(context.Context, string, string, time.Time) (bool, error) {
	return true, nil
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

	enrollmentToken, expiresAt, err := service.CreateEnrollment(context.Background(), "user-1", "org-1", "docker-host")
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
	if agent.OrganizationID != "org-1" || agent.CreatedByUserID != "user-1" {
		t.Fatalf("enrolled agent lost owner association: %+v", agent)
	}
	if credential == "" || bytes.Equal(repository.credentialHash, []byte(credential)) {
		t.Fatal("agent credential was not returned separately from its stored hash")
	}
}

func TestReplaceEnrollmentInvalidatesPreviousToken(t *testing.T) {
	repository := &agentRepositoryStub{}
	service := NewAgentService(repository, 10*time.Minute, 2*time.Minute)

	previousToken, _, err := service.CreateEnrollment(context.Background(), "user-1", "org-1", "docker-host")
	if err != nil {
		t.Fatal(err)
	}
	replacementToken, expiresAt, err := service.ReplaceEnrollment(
		context.Background(),
		"user-1",
		"org-1",
		"docker-host",
		previousToken,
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
	_, _, err := service.CreateEnrollment(context.Background(), "user-1", "", "docker-host")
	if !errors.Is(err, ErrInvalidOrganizationID) {
		t.Fatalf("error = %v, want ErrInvalidOrganizationID", err)
	}
}

func TestHeartbeatRequiresKnownRuntimeStatus(t *testing.T) {
	service := NewAgentService(&agentRepositoryStub{}, time.Minute, time.Minute)
	err := service.Heartbeat(context.Background(), "credential", "v1", "unknown")
	if !errors.Is(err, ErrInvalidAgentRuntimeStatus) {
		t.Fatalf("error = %v, want ErrInvalidAgentRuntimeStatus", err)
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
